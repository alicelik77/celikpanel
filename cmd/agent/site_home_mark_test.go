package main

import (
	"errors"
	"fmt"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// D-053 (14 December 2026, reviews A-S2, A-S3, B-B2): a site's home carries a
// root-only mark (the domain's id and the creation's identity); every removal
// of a home proves it. Each test below fails when its check is removed.

func TestSiteHomeMarkRoundTripsAndRefusesWhatItDidNotWrite(t *testing.T) {
	mark := siteHomeMark{DomainID: 11, Creation: testCreationID}
	got, err := parseSiteHomeMark(mark.encode())
	if err != nil || got != mark {
		t.Fatalf("round trip %+v %v", got, err)
	}
	for _, text := range []string{"", "v1 domain=11", "v2 domain=11 creation=" + testCreationID, "v1 domain=011 creation=" + testCreationID,
		"v1 domain=0 creation=" + testCreationID, "v1 domain=11 creation=XYZ", "v1 creation=" + testCreationID + " domain=11"} {
		if _, err := parseSiteHomeMark(text); err == nil {
			t.Fatalf("%q was read as a mark", text)
		}
	}
}

func TestProveSiteHomeComparesTheMarkWithTheRequest(t *testing.T) {
	ours := siteHomeMark{DomainID: 11, Creation: testCreationID}
	other := "fedcba9876543210fedcba9876543210"
	for _, c := range []struct {
		name     string
		exists   bool
		existErr error
		mark     *siteHomeMark
		readErr  error
		creation string
		want     siteHomeProof
	}{
		{"no folder", false, nil, nil, nil, "", siteHomeAbsent},
		{"this domain's", true, nil, &ours, nil, "", siteHomeOurs},
		{"this creation's", true, nil, &ours, nil, testCreationID, siteHomeOurs},
		{"another creation of this domain", true, nil, &ours, nil, other, siteHomeOtherMark},
		{"another domain's", true, nil, &siteHomeMark{DomainID: 12, Creation: testCreationID}, nil, "", siteHomeOtherMark},
		{"no mark", true, nil, nil, errSiteHomeMarkAbsent, "", siteHomeNoMark},
		{"a mark this version did not write", true, nil, nil, errSiteHomeMarkForeign, "", siteHomeOtherMark},
		{"the mark unread", true, nil, nil, errors.New("EIO"), "", siteHomeUnread},
		{"the folder unread", false, errors.New("EACCES"), nil, nil, "", siteHomeUnread},
	} {
		got := proveSiteHome(func(string) (bool, error) { return c.exists, c.existErr }, func(string) (siteHomeMark, error) {
			if c.mark != nil {
				return *c.mark, nil
			}
			return siteHomeMark{}, c.readErr
		}, "/var/www/celikpanel/sites/example.test", 11, c.creation)
		if got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}

// CreateSite marks the home right after making it, before anything else is
// made in it or for it; a file system that refuses the mark refuses the site
// (typed), and the just-made empty home is taken away.
func TestCreateSiteMarksTheHomeBeforeAnythingElse(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleCreateRequest(t)
	fake := &fakeSiteLifecycle{failures: map[string]error{}, expectedSocket: "/var/run/php/php8.3-fpm-site13.sock"}
	reply := &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if len(fake.markWritten) != 1 || fake.markWritten[0] != (siteHomeMark{DomainID: 11, Creation: testCreationID}) {
		t.Fatalf("mark %+v calls %v", fake.markWritten, fake.calls)
	}
	mark, firstMkdir := callIndex(fake.calls, "mark-home"), callIndex(fake.calls, "mkdir-all")
	if firstMkdir < 0 || mark != firstMkdir+1 {
		t.Fatalf("the mark is not right after the home: %v", fake.calls)
	}
	for _, later := range []string{"create-user", "set-ownership", "create-pool", "write-placeholder", "apply-vhost"} {
		if i := callIndex(fake.calls, later); i >= 0 && i < mark {
			t.Fatalf("%s ran before the mark: %v", later, fake.calls)
		}
	}

	refused := &fakeSiteLifecycle{failures: map[string]error{"mark-home": errors.New("operation not supported")}}
	reply = &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, refused).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if reply.Success || reply.ErrorCode != transport.SiteHomeMarkRefused {
		t.Fatalf("reply %+v", reply)
	}
	if callIndex(refused.calls, "remove-all") < 0 || callIndex(refused.calls, "create-user") >= 0 || callIndex(refused.calls, "mkdir-all") != callIndex(refused.calls, "mark-home")-1 {
		t.Fatalf("calls %v", refused.calls)
	}
	// Review S7: nothing else was made, and the take-back was complete.
	for _, made := range []string{"create-pool", "apply-vhost", "write-placeholder", "set-ownership"} {
		if callIndex(refused.calls, made) >= 0 {
			t.Fatalf("%s after a refused mark: %v", made, refused.calls)
		}
	}
	if strings.Contains(reply.ErrorMessage, "automatic rollback is incomplete") {
		t.Fatalf("reply %+v", reply)
	}

	// A request without a creation identity is refused before anything.
	none := &fakeSiteLifecycle{failures: map[string]error{}}
	req.CreationID = ""
	reply = &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, none).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if reply.Success || len(none.calls) != 0 {
		t.Fatalf("without an identity: %+v %v", reply, none.calls)
	}
}

// A person's deletion whose home is marked for another domain id (a later
// site of the same name) leaves the home, the account and what is keyed by
// the name; the answer names the folder kept and why. What is keyed by the
// site's own ids goes.
func TestDeleteSiteLeavesAHomeItDoesNotProve(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	fake := &fakeSiteLifecycle{home: req.SiteHome, folderLeft: true, userExists: true, mark: &siteHomeMark{DomainID: 99, Creation: testCreationID}, failures: map[string]error{}}
	resp := &DeleteSiteResponse{}
	if err := lifecycleTestAgent(t, fake).DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	if resp.HomeKept == nil || resp.HomeKept.Reason != transport.SiteHomeKeptOtherSite || resp.HomeKept.Folder != req.SiteHome || resp.NotDeleted != "" {
		t.Fatalf("response %+v", resp)
	}
	for _, never := range []string{"remove-vhost", "remove-all", "delete-user", "kill-user", "close-sign-in", "lookup-user"} {
		if callIndex(fake.calls, never) >= 0 {
			t.Fatalf("%s ran on a home not proved this site's: %v", never, fake.calls)
		}
	}
	if callIndex(fake.calls, "remove-app-unit") < 0 || callIndex(fake.calls, "delete-pool") < 0 {
		t.Fatalf("what is keyed by the site's ids stayed: %v", fake.calls)
	}

	// This domain's own home is removed.
	fake = &fakeSiteLifecycle{home: req.SiteHome, folderLeft: true, mark: &siteHomeMark{DomainID: 11, Creation: testCreationID}, failures: map[string]error{}}
	resp = &DeleteSiteResponse{}
	if err := lifecycleTestAgent(t, fake).DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	if resp.HomeKept != nil || callIndex(fake.calls, "remove-all") < 0 || callIndex(fake.calls, "remove-vhost") < 0 {
		t.Fatalf("own home: %+v %v", resp, fake.calls)
	}
}

// Review S5 (14 December 2026): a person's deletion of a site whose folder
// exists without any mark, or whose mark cannot be read, is refused before
// anything of the site is closed or removed: no tool step is closed, the web
// server file, the account, its sessions, its access record and the folder
// all stay, and the answer says "not deleted" with its typed reason. The
// check the Panel asks first answers the same, and with a proved or absent
// home it answers that the deletion may go on, without doing anything.
func TestDeleteSiteOfAFolderWithoutTheMarkIsNotHalfDone(t *testing.T) {
	withLifecycleTestBuild(t)
	for name, c := range map[string]struct {
		failures map[string]error
		reason   string
	}{
		"no mark":         {map[string]error{}, transport.SiteNotDeletedNoMark},
		"unreadable mark": {map[string]error{"read-mark": errors.New("EIO")}, transport.SiteNotDeletedUnreadable},
	} {
		for _, check := range []bool{false, true} {
			req := validLifecycleDeleteRequest(t)
			req.CheckOnly = check
			fake := &fakeSiteLifecycle{home: req.SiteHome, folderLeft: true, userExists: true, failures: c.failures}
			agent := lifecycleTestAgent(t, fake)
			agent.siteOps.closeToolSteps = func(int) (func(), error) {
				fake.calls = append(fake.calls, "close-tool-steps")
				return func() {}, nil
			}
			agent.siteOps.forgetAccess = func(string) { fake.calls = append(fake.calls, "forget-access") }
			agent.siteOps.forgetLogins = func(string) error { return fake.call("forget-logins") }
			agent.siteOps.forgetView = func(string) error { return fake.call("forget-view") }
			resp := &DeleteSiteResponse{}
			if err := agent.DeleteSite(&req, resp); err != nil {
				t.Fatal(err)
			}
			if resp.Success || resp.NotDeleted != c.reason || resp.HomeKept == nil || resp.HomeKept.Folder != req.SiteHome ||
				!strings.Contains(resp.Error, "not deleted") {
				t.Fatalf("%s (check %v): response %+v", name, check, resp)
			}
			for _, call := range fake.calls {
				if call != "path-exists" && call != "read-mark" {
					t.Fatalf("%s (check %v): %s ran before the refusal: %v", name, check, call, fake.calls)
				}
			}
		}
	}

	// The check of a proved home, and of an absent one, lets the deletion go
	// on and does nothing.
	for name, fake := range map[string]*fakeSiteLifecycle{
		"proved": {folderLeft: true, userExists: true, mark: &siteHomeMark{DomainID: 11, Creation: testCreationID}, failures: map[string]error{}},
		"absent": {userExists: true, failures: map[string]error{}},
	} {
		req := validLifecycleDeleteRequest(t)
		req.CheckOnly = true
		fake.home = req.SiteHome
		resp := &DeleteSiteResponse{}
		if err := lifecycleTestAgent(t, fake).DeleteSite(&req, resp); err != nil {
			t.Fatal(err)
		}
		if !resp.Success || resp.NotDeleted != "" {
			t.Fatalf("%s: check %+v", name, resp)
		}
		for _, call := range fake.calls {
			if call != "path-exists" && call != "read-mark" {
				t.Fatalf("%s: the check ran %s: %v", name, call, fake.calls)
			}
		}
	}
	// A creation's take-back is never only checked.
	req := validLifecycleDeleteRequest(t)
	req.CheckOnly, req.CreationID = true, testCreationID
	fake := &fakeSiteLifecycle{home: req.SiteHome, failures: map[string]error{}}
	resp := &DeleteSiteResponse{}
	if err := lifecycleTestAgent(t, fake).DeleteSite(&req, resp); err != nil || resp.Success || len(fake.calls) != 0 {
		t.Fatalf("a checked take-back: %v %+v %v", err, resp, fake.calls)
	}
}

// A creation's compensation removes only what that request made: the home
// whose mark holds its creation identity. A folder of the name the request
// did not make (an earlier site's, met because the answer was lost after
// the Agent refused) is left; with no folder at all nothing keyed by the name
// is touched.
func TestDeleteSiteCompensationRemovesOnlyWhatItsCreationMade(t *testing.T) {
	withLifecycleTestBuild(t)
	for name, c := range map[string]struct {
		folder  bool
		mark    *siteHomeMark
		removed bool
	}{
		"its own home":                {true, &siteHomeMark{DomainID: 11, Creation: testCreationID}, true},
		"an earlier site's home":      {true, &siteHomeMark{DomainID: 11, Creation: "fedcba9876543210fedcba9876543210"}, false},
		"a home without a mark":       {true, nil, false},
		"no home (refused or undone)": {false, nil, false},
	} {
		req := validLifecycleDeleteRequest(t)
		req.CreationID = testCreationID
		fake := &fakeSiteLifecycle{home: req.SiteHome, folderLeft: c.folder, userExists: c.folder, mark: c.mark, failures: map[string]error{}}
		resp := &DeleteSiteResponse{}
		if err := lifecycleTestAgent(t, fake).DeleteSite(&req, resp); err != nil {
			t.Fatal(err)
		}
		for _, step := range []string{"remove-all", "remove-vhost", "delete-user"} {
			if (callIndex(fake.calls, step) >= 0) != c.removed {
				t.Fatalf("%s: %s ran=%t: %v", name, step, !c.removed, fake.calls)
			}
		}
	}
	req := validLifecycleDeleteRequest(t)
	req.CreationID = "not an identity"
	fake := &fakeSiteLifecycle{home: req.SiteHome, failures: map[string]error{}}
	resp := &DeleteSiteResponse{}
	if err := lifecycleTestAgent(t, fake).DeleteSite(&req, resp); err != nil || resp.Success || len(fake.calls) != 0 {
		t.Fatalf("invalid identity: %v %+v %v", err, resp, fake.calls)
	}
}

// Reviews B-B1 and S6: on a site's deletion sign-in is closed first (the
// account locked, its record line gone, its FTP logins' passwords removed),
// then every process of the account ends, and only then is its folder
// detached or anything of it removed. Sign-in that cannot be closed, or a
// process that cannot be ended, stops the deletion with nothing of the
// account removed; an account that cannot be removed keeps its home. The
// site's kept staging folders go by the domain's id (review A-M6).
func TestDeleteSiteEndsEveryProcessBeforeTheFolderIsForgotten(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	run := func(failures map[string]error) (*fakeSiteLifecycle, *DeleteSiteResponse) {
		fake := &fakeSiteLifecycle{home: req.SiteHome, folderLeft: true, userExists: true, mark: &siteHomeMark{DomainID: 11, Creation: testCreationID}, failures: failures}
		agent := lifecycleTestAgent(t, fake)
		agent.siteOps.forgetLogins = func(string) error { return fake.call("forget-logins") }
		agent.siteOps.forgetView = func(string) error { return fake.call("forget-view") }
		agent.siteOps.holdAccessGoing = func(string) func() {
			fake.calls = append(fake.calls, "hold-going")
			return func() { fake.calls = append(fake.calls, "release-going") }
		}
		agent.siteOps.removeStaging = func(id int) error {
			if id != 11 {
				t.Fatalf("staging of domain %d", id)
			}
			return fake.call("remove-staging")
		}
		resp := &DeleteSiteResponse{}
		if err := agent.DeleteSite(&req, resp); err != nil {
			t.Fatal(err)
		}
		return fake, resp
	}
	fake, resp := run(map[string]error{})
	order := []string{"hold-going", "close-sign-in", "kill-user", "forget-logins", "forget-view", "delete-user", "remove-all", "remove-staging", "release-going"}
	last := -1
	for _, step := range order {
		i := callIndex(fake.calls, step)
		if i <= last {
			t.Fatalf("%s out of order: %v (%+v)", step, fake.calls, resp)
		}
		last = i
	}

	fake, resp = run(map[string]error{"close-sign-in": errors.New("usermod failed")})
	if resp.Success || !strings.Contains(resp.Error, "sign-in") || resp.Incomplete != "" {
		t.Fatalf("response %+v", resp)
	}
	for _, never := range []string{"kill-user", "forget-logins", "forget-view", "delete-user", "remove-all"} {
		if callIndex(fake.calls, never) >= 0 {
			t.Fatalf("%s ran while sign-in was open: %v", never, fake.calls)
		}
	}
	if callIndex(fake.calls, "release-going") < 0 {
		t.Fatalf("the hold was not released: %v", fake.calls)
	}

	// A process that cannot be ended: the deletion stops, typed, before the
	// folder is detached, the account removed or the home touched.
	fake, resp = run(map[string]error{"kill-user": errSiteProcessesLeft})
	if resp.Success || resp.Incomplete != transport.SiteDeleteIncompleteProcesses || !strings.Contains(resp.Error, "example_test") {
		t.Fatalf("kill failure: %+v %v", resp, fake.calls)
	}
	for _, never := range []string{"forget-logins", "forget-view", "delete-user", "remove-all"} {
		if callIndex(fake.calls, never) >= 0 {
			t.Fatalf("%s ran while a process of the account was left: %v", never, fake.calls)
		}
	}

	// An account whose removal failed keeps its home.
	fake, resp = run(map[string]error{"delete-user": errors.New("userdel: user is logged in")})
	if resp.Success || callIndex(fake.calls, "delete-user") < 0 || callIndex(fake.calls, "remove-all") >= 0 {
		t.Fatalf("account kept: %+v %v", resp, fake.calls)
	}
	// FTP logins or the access folder that cannot be removed keep the home.
	for _, step := range []string{"forget-logins", "forget-view"} {
		fake, resp = run(map[string]error{step: errors.New("refused")})
		if resp.Success || callIndex(fake.calls, "remove-all") >= 0 || callIndex(fake.calls, "delete-user") >= 0 {
			t.Fatalf("%s failure: %+v %v", step, resp, fake.calls)
		}
	}
}

// Review S6: every process of the account's uid is ended through its
// descriptor: one that ignores SIGTERM gets SIGKILL after the grace, and the
// list is read again until none is left. A process that cannot be ended
// within the bound is errSiteProcessesLeft. Processes of other uids are
// never signalled.
func TestSiteAccountProcessesEndEvenWhenTheyIgnoreSIGTERM(t *testing.T) {
	type running struct {
		process fileAccessProcess
		ignores bool
	}
	savedLookup, savedList, savedSignal := fileAccessLookupAccount, fileAccessProcesses, siteAccountSignal
	savedGrace, savedLimit, savedWait := siteProcessGrace, siteProcessLimit, siteProcessWait
	t.Cleanup(func() {
		fileAccessLookupAccount, fileAccessProcesses, siteAccountSignal = savedLookup, savedList, savedSignal
		siteProcessGrace, siteProcessLimit, siteProcessWait = savedGrace, savedLimit, savedWait
	})
	siteProcessGrace, siteProcessLimit, siteProcessWait = 50*time.Millisecond, 400*time.Millisecond, 5*time.Millisecond
	fileAccessLookupAccount = func(name string) (fileAccessAccount, error) {
		return fileAccessAccount{Name: name, UID: 4100}, nil
	}
	var table []running
	var signals []string
	fileAccessProcesses = func() ([]fileAccessProcess, error) {
		var out []fileAccessProcess
		for _, r := range table {
			out = append(out, r.process)
		}
		return out, nil
	}
	remove := func(pid int) {
		for i, r := range table {
			if r.process.PID == pid {
				table = append(table[:i], table[i+1:]...)
				return
			}
		}
	}
	unkillable := false
	siteAccountSignal = func(process fileAccessProcess, uid int, sig syscall.Signal) error {
		if uid != 4100 || !runsAsUID(process, uid) {
			t.Fatalf("signal to process %d of %v", process.PID, process.UIDs)
		}
		signals = append(signals, fmt.Sprintf("%d:%s", process.PID, sig))
		if unkillable {
			return nil
		}
		for _, r := range table {
			if r.process.PID == process.PID && (sig == syscall.SIGKILL || !r.ignores) {
				remove(process.PID)
				break
			}
		}
		return nil
	}
	table = []running{
		{fileAccessProcess{PID: 11, UIDs: []int{4100, 4100, 4100, 4100}}, false},
		{fileAccessProcess{PID: 12, UIDs: []int{4100, 4100, 4100, 4100}}, true},
		{fileAccessProcess{PID: 13, UIDs: []int{0, 0, 0, 0}}, true},
		{fileAccessProcess{PID: 14, UIDs: []int{4200, 4200, 4200, 4200}}, true},
	}
	if err := endSiteAccountProcesses("example_test"); err != nil {
		t.Fatalf("end: %v (signals %v)", err, signals)
	}
	if len(table) != 2 || table[0].process.PID != 13 || table[1].process.PID != 14 {
		t.Fatalf("left %+v", table)
	}
	if !strings.Contains(strings.Join(signals, " "), "12:killed") || strings.Contains(strings.Join(signals, " "), "11:killed") {
		t.Fatalf("signals %v", signals)
	}

	// The seam that ends nothing: the bound says so.
	unkillable, signals = true, nil
	table = []running{{fileAccessProcess{PID: 21, UIDs: []int{4100, 4100, 4100, 4100}}, true}}
	if err := endSiteAccountProcesses("example_test"); !errors.Is(err, errSiteProcessesLeft) {
		t.Fatalf("an unkillable process: %v", err)
	}
	// A missing account has nothing to end.
	fileAccessLookupAccount = func(string) (fileAccessAccount, error) { return fileAccessAccount{}, errFileAccessNoAccount }
	if err := endSiteAccountProcesses("example_test"); err != nil {
		t.Fatal(err)
	}
}
