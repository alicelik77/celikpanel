package main

import (
	"errors"
	"os"
	"os/user"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

type fakeSiteLifecycle struct {
	home                     string
	userExists               bool
	userHome                 string
	calls                    []string
	failures                 map[string]error
	expectedSocket           string
	userCreatedOnCreateError bool
	// folderLeft: the site's folder (<sites>/<domain>) is already there.
	folderLeft bool
	// reach: the operations carry the reach table's account step
	// ("reach-add", "reach-remove").
	reach bool
	// mark is what the folder at the site's home carries (D-053); nil: no
	// mark. markWritten records what a creation wrote.
	mark        *siteHomeMark
	markWritten []siteHomeMark
}

func (fake *fakeSiteLifecycle) call(name string) error {
	fake.calls = append(fake.calls, name)
	return fake.failures[name]
}

func (fake *fakeSiteLifecycle) operations() *siteLifecycleOps {
	ops := fake.baseOperations()
	if fake.reach {
		ops.reachAccount = func(_ string, remove bool) error {
			if remove {
				return fake.call("reach-remove")
			}
			return fake.call("reach-add")
		}
	}
	return ops
}

func (fake *fakeSiteLifecycle) baseOperations() *siteLifecycleOps {
	return &siteLifecycleOps{
		prepareChallengeRoot: func(*ApplyVhostRequest) error {
			return fake.call("prepare-challenge")
		},
		pathExists: func(string) (bool, error) {
			if err := fake.call("path-exists"); err != nil {
				return false, err
			}
			return fake.folderLeft, nil
		},
		mkdirAll: func(string, os.FileMode) error {
			return fake.call("mkdir-all")
		},
		lookupUser: func(name string) (*user.User, error) {
			fake.calls = append(fake.calls, "lookup-user")
			if err := fake.failures["lookup-user"]; err != nil {
				return nil, err
			}
			if !fake.userExists {
				return nil, user.UnknownUserError(name)
			}
			home := fake.userHome
			if home == "" {
				home = fake.home
			}
			return &user.User{Username: name, Uid: "2001", HomeDir: home}, nil
		},
		createUser: func(string, string, string) (bool, error) {
			if err := fake.call("create-user"); err != nil {
				if fake.userCreatedOnCreateError {
					fake.userExists = true
				}
				return fake.userCreatedOnCreateError, err
			}
			fake.userExists = true
			return true, nil
		},
		deleteUser: func(string) error {
			if err := fake.call("delete-user"); err != nil {
				return err
			}
			fake.userExists = false
			return nil
		},
		killUser: func(string) error {
			return fake.call("kill-user")
		},
		setOwnership: func(string, string) error {
			return fake.call("set-ownership")
		},
		createPool: func(int, string, string) (string, error) {
			if err := fake.call("create-pool"); err != nil {
				return "", err
			}
			return fake.expectedSocket, nil
		},
		deletePool: func(int, string) error {
			return fake.call("delete-pool")
		},
		writeFileExclusive: func(string, []byte, os.FileMode) error {
			return fake.call("write-placeholder")
		},
		applyLayout: func(string, string) error {
			return fake.call("apply-layout")
		},
		applyVhost: func(string, string) error {
			return fake.call("apply-vhost")
		},
		removeVhost: func(string) error {
			return fake.call("remove-vhost")
		},
		removeAppUnit: func(int) error {
			return fake.call("remove-app-unit")
		},
		removeAll: func(string) error {
			return fake.call("remove-all")
		},
		closeHome: func(string) error {
			return fake.call("close-home")
		},
		closeSignIn: func(string) error {
			return fake.call("close-sign-in")
		},
		markHome: func(_ string, mark siteHomeMark) error {
			if err := fake.call("mark-home"); err != nil {
				return err
			}
			fake.markWritten = append(fake.markWritten, mark)
			return nil
		},
		readHomeMark: func(string) (siteHomeMark, error) {
			fake.calls = append(fake.calls, "read-mark")
			if err := fake.failures["read-mark"]; err != nil {
				return siteHomeMark{}, err
			}
			if fake.mark == nil {
				return siteHomeMark{}, errSiteHomeMarkAbsent
			}
			return *fake.mark, nil
		},
	}
}

func lifecycleTestAgent(t *testing.T, fake *fakeSiteLifecycle) *Agent {
	t.Helper()
	generator, err := services.NewNginxGenerator()
	if err != nil {
		t.Fatal(err)
	}
	return &Agent{nginxGen: generator, siteOps: fake.operations()}
}

func withLifecycleTestBuild(t *testing.T) {
	t.Helper()
	previous := buildCommit
	buildCommit = "lifecycle-test"
	t.Cleanup(func() { buildCommit = previous })
}

func validLifecycleCreateRequest(t *testing.T) transport.CreateSiteRequest {
	t.Helper()
	documentRoot, err := hostingpath.DocumentRoot("example.test")
	if err != nil {
		t.Fatal(err)
	}
	return transport.CreateSiteRequest{
		ExpectedBuildCommit: "lifecycle-test",
		SiteID:              13,
		SubscriptionID:      7,
		DomainID:            11,
		Domain:              "example.test",
		DocumentRoot:        documentRoot,
		ProjectType:         "php",
		PHPVersion:          "8.3",
		SSLType:             "none",
		Username:            services.SiteUsername("example.test"),
		Password:            "test-password",
		CreationID:          testCreationID,
	}
}

// testCreationID is a creation request identity of the tests.
const testCreationID = "0123456789abcdef0123456789abcdef"

func validLifecycleDeleteRequest(t *testing.T) DeleteSiteRequest {
	t.Helper()
	home, err := hostingpath.SiteHome("example.test")
	if err != nil {
		t.Fatal(err)
	}
	return DeleteSiteRequest{
		ExpectedBuildCommit: "lifecycle-test",
		SiteID:              13,
		SubscriptionID:      7,
		DomainID:            11,
		Domain:              "example.test",
		Username:            services.SiteUsername("example.test"),
		PHPVersion:          "8.3",
		SiteHome:            home,
	}
}

func TestCreateSiteRefusesAnExistingSystemUserBeforeMutation(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleCreateRequest(t)
	home, _ := hostingpath.SiteHome(req.Domain)
	fake := &fakeSiteLifecycle{
		home:       home,
		userExists: true,
		failures:   map[string]error{},
	}
	reply := &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if reply.Success || !strings.Contains(reply.ErrorMessage, "system user already exists") {
		t.Fatalf("CreateSite reply = %#v", reply)
	}
	if strings.Contains(strings.Join(fake.calls, ","), "create-user") {
		t.Fatalf("existing user was mutated: %v", fake.calls)
	}
}

func TestCreateSiteRollsBackEveryPossibleResourceOnVhostFailure(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleCreateRequest(t)
	home, _ := hostingpath.SiteHome(req.Domain)
	fake := &fakeSiteLifecycle{
		home:           home,
		failures:       map[string]error{"apply-vhost": errors.New("sensitive /etc/nginx detail")},
		expectedSocket: "/var/run/php/php8.3-fpm-site13.sock",
	}
	reply := &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if reply.Success {
		t.Fatal("failed nginx activation reported success")
	}
	if strings.Contains(reply.ErrorMessage, "/etc/nginx") {
		t.Fatalf("privileged detail leaked to client: %q", reply.ErrorMessage)
	}
	joined := strings.Join(fake.calls, ",")
	for _, required := range []string{"delete-pool", "kill-user", "delete-user", "remove-all"} {
		if !strings.Contains(joined, required) {
			t.Fatalf("missing rollback %q in %v", required, fake.calls)
		}
	}
}

// TestCreateSiteReachEntryRightAfterTheAccount (R4a second fix round, M-8):
// the new account's reach entry is added right after the account exists,
// before anything that can run the site's code (its PHP-FPM pool, its files,
// its web server entry); a refused entry refuses the site with its code and
// takes back what was made (the entry first, then the account and its
// files); a later failure takes the entry back too.
func TestCreateSiteReachEntryRightAfterTheAccount(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleCreateRequest(t)
	home, _ := hostingpath.SiteHome(req.Domain)
	index := func(calls []string, name string) int {
		for i, c := range calls {
			if c == name {
				return i
			}
		}
		return -1
	}

	// Made: the entry right after the account, before the pool, the files
	// and the web server entry.
	fake := &fakeSiteLifecycle{home: home, failures: map[string]error{}, expectedSocket: "/var/run/php/php8.3-fpm-site13.sock", reach: true}
	reply := &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	add := index(fake.calls, "reach-add")
	if !reply.Success || add != index(fake.calls, "create-user")+1 {
		t.Fatalf("reply %#v, calls %v", reply, fake.calls)
	}
	for _, later := range []string{"set-ownership", "create-pool", "write-placeholder", "apply-layout", "apply-vhost"} {
		if i := index(fake.calls, later); i < add {
			t.Fatalf("%s ran before the reach entry: %v", later, fake.calls)
		}
	}
	if index(fake.calls, "reach-remove") >= 0 {
		t.Fatalf("a made site's entry was taken back: %v", fake.calls)
	}

	// Refused: nothing that can run the site's code was made; the entry, the
	// account and its files are taken back, the entry first.
	fake = &fakeSiteLifecycle{home: home, failures: map[string]error{"reach-add": errors.New("nft could not change the loaded reach table: Error: x")}, reach: true}
	reply = &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if reply.Success || reply.ErrorCode != transport.SiteReachRefused || strings.Contains(reply.ErrorMessage, "nft") || strings.Contains(reply.ErrorMessage, "rollback is incomplete") {
		t.Fatalf("refused entry: reply %#v", reply)
	}
	for _, never := range []string{"set-ownership", "create-pool", "write-placeholder", "apply-layout", "apply-vhost"} {
		if index(fake.calls, never) >= 0 {
			t.Fatalf("%s ran after the refused entry: %v", never, fake.calls)
		}
	}
	remove, deleteUser, removeAll := index(fake.calls, "reach-remove"), index(fake.calls, "delete-user"), index(fake.calls, "remove-all")
	if remove < 0 || deleteUser < remove || removeAll < remove {
		t.Fatalf("refused entry: the rollback %v", fake.calls)
	}

	// A later failure takes the entry back with the rest.
	fake = &fakeSiteLifecycle{home: home, failures: map[string]error{"apply-vhost": errors.New("x")}, expectedSocket: "/var/run/php/php8.3-fpm-site13.sock", reach: true}
	reply = &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if reply.Success || reply.ErrorCode == transport.SiteReachRefused || index(fake.calls, "reach-remove") < 0 || index(fake.calls, "reach-remove") > index(fake.calls, "delete-user") {
		t.Fatalf("a later failure: reply %#v, calls %v", reply, fake.calls)
	}
}

func TestCreateSiteDoesNotDeleteAnUncreatedUserAfterAtomicUseraddFailure(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleCreateRequest(t)
	home, _ := hostingpath.SiteHome(req.Domain)
	fake := &fakeSiteLifecycle{
		home:     home,
		failures: map[string]error{"create-user": errors.New("useradd collision detail")},
	}
	reply := &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if reply.Success || !strings.Contains(reply.ErrorMessage, "system user creation") {
		t.Fatalf("CreateSite reply = %#v", reply)
	}
	joined := strings.Join(fake.calls, ",")
	if strings.Contains(joined, "delete-user") || strings.Contains(joined, "kill-user") {
		t.Fatalf("an uncreated user was touched during rollback: %v", fake.calls)
	}
	if !strings.Contains(joined, "remove-all") {
		t.Fatalf("created site home was not rolled back: %v", fake.calls)
	}
}

func TestCreateSiteRollsBackAUserCreatedBeforePasswordFailure(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleCreateRequest(t)
	home, _ := hostingpath.SiteHome(req.Domain)
	fake := &fakeSiteLifecycle{
		home:                     home,
		userCreatedOnCreateError: true,
		failures:                 map[string]error{"create-user": errors.New("password setup detail")},
	}
	reply := &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if reply.Success {
		t.Fatalf("CreateSite reply = %#v", reply)
	}
	joined := strings.Join(fake.calls, ",")
	for _, required := range []string{"kill-user", "delete-user", "remove-all"} {
		if !strings.Contains(joined, required) {
			t.Fatalf("partially created user rollback missed %q: %v", required, fake.calls)
		}
	}
}

func TestCreateSiteReportsIncompleteRollbackWithoutLeakingDetail(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleCreateRequest(t)
	home, _ := hostingpath.SiteHome(req.Domain)
	fake := &fakeSiteLifecycle{
		home: home,
		failures: map[string]error{
			"create-pool": errors.New("pool create secret"),
			"delete-pool": errors.New("pool rollback secret"),
		},
		expectedSocket: "/var/run/php/php8.3-fpm-site13.sock",
	}
	reply := &transport.CreateSiteResponse{}
	if err := lifecycleTestAgent(t, fake).CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(reply.ErrorMessage, "automatic rollback is incomplete") {
		t.Fatalf("CreateSite error = %q", reply.ErrorMessage)
	}
	if strings.Contains(reply.ErrorMessage, "secret") {
		t.Fatalf("rollback detail leaked to client: %q", reply.ErrorMessage)
	}
}

func TestDeleteSiteNeverReportsSuccessAfterPartialCleanup(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	fake := &fakeSiteLifecycle{
		home:     req.SiteHome,
		failures: map[string]error{"remove-app-unit": errors.New("systemd private detail")},
	}
	resp := &DeleteSiteResponse{}
	if err := lifecycleTestAgent(t, fake).DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	if resp.Success || !strings.Contains(resp.Error, "application unit") {
		t.Fatalf("DeleteSite response = %#v", resp)
	}
	if strings.Contains(resp.Error, "private detail") {
		t.Fatalf("privileged detail leaked to client: %q", resp.Error)
	}
	if !strings.Contains(strings.Join(fake.calls, ","), "remove-all") {
		t.Fatalf("retry-friendly cleanup did not continue: %v", fake.calls)
	}
}

func TestDeleteSiteStopsBeforeTenantDestructionWhenVhostRemovalFails(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	fake := &fakeSiteLifecycle{
		home:     req.SiteHome,
		failures: map[string]error{"remove-vhost": errors.New("nginx private detail")},
	}
	resp := &DeleteSiteResponse{}
	if err := lifecycleTestAgent(t, fake).DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	if resp.Success || resp.Error != "site cleanup incomplete: nginx vhost" {
		t.Fatalf("DeleteSite response = %#v", resp)
	}
	if strings.Contains(resp.Error, "private detail") {
		t.Fatalf("privileged detail leaked to client: %q", resp.Error)
	}
	joined := strings.Join(fake.calls, ",")
	for _, forbidden := range []string{"remove-app-unit", "delete-pool", "delete-user", "remove-all"} {
		if strings.Contains(joined, forbidden) {
			t.Fatalf("tenant resource %q was mutated behind a live vhost: %v", forbidden, fake.calls)
		}
	}
}

// An account of the name whose home is outside the hosting tree is refused
// and the deletion stays incomplete. (An account whose home is ANOTHER
// site's is that site's and is left alone: site_account_proof_test.go.)
func TestDeleteSiteRefusesMismatchedUserHome(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	fake := &fakeSiteLifecycle{
		home:       req.SiteHome,
		userExists: true,
		userHome:   "/home/someone",
		failures:   map[string]error{},
	}
	resp := &DeleteSiteResponse{}
	if err := lifecycleTestAgent(t, fake).DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	if resp.Success || !strings.Contains(resp.Error, "system user") {
		t.Fatalf("DeleteSite response = %#v", resp)
	}
	if strings.Contains(strings.Join(fake.calls, ","), "delete-user") {
		t.Fatalf("mismatched user was deleted: %v", fake.calls)
	}
}

func TestDeleteSiteRejectsMismatchedImmutableHomeBeforeMutation(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleDeleteRequest(t)
	// Another site's folder (D-053): the home must be the one the request's
	// own domain names.
	req.SiteHome = "/var/www/celikpanel/sites/other.test"
	fake := &fakeSiteLifecycle{home: req.SiteHome, failures: map[string]error{}}
	resp := &DeleteSiteResponse{}
	if err := lifecycleTestAgent(t, fake).DeleteSite(&req, resp); err != nil {
		t.Fatal(err)
	}
	if resp.Success || !strings.Contains(resp.Error, "does not match the site's domain") {
		t.Fatalf("DeleteSite response = %#v", resp)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("mismatched identity reached privileged operations: %v", fake.calls)
	}
}
