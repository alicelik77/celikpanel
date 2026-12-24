package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/hostname"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

const siteMutationLockStripeCount = 256

// siteMutationLocks: one lock per site (S4 R2a review B10: not striped, so
// a site being moved never makes an unrelated site's change wait).
var siteMutationLocks perIDMutex
var siteUsernameLockStripes [siteMutationLockStripeCount]sync.Mutex

func siteMutationMutex(siteID int) *sync.Mutex {
	return siteMutationLocks.of(siteID)
}

func siteUsernameMutex(username string) *sync.Mutex {
	var hash uint32 = 2166136261
	for i := 0; i < len(username); i++ {
		hash ^= uint32(username[i])
		hash *= 16777619
	}
	return &siteUsernameLockStripes[hash%siteMutationLockStripeCount]
}

type siteLifecycleOps struct {
	// prepareHostingRoot proves and prepares the directories above the
	// hosting base; a block is a typed refusal (hosting_root.go). Nil skips
	// it (component tests that exercise other stages).
	// prepareHostingRoot, barındırma kökünün üstündeki dizinleri kanıtlar ve
	// hazırlar; blok tipli bir rettir. Nil atlar (başka aşamaları deneyen
	// bileşen testleri).
	prepareHostingRoot   func() (*hostingpath.TraversalBlock, error)
	prepareChallengeRoot func(*ApplyVhostRequest) error
	pathExists           func(string) (bool, error)
	mkdirAll             func(string, os.FileMode) error
	lookupUser           func(string) (*user.User, error)
	createUser           func(string, string, string) (bool, error)
	deleteUser           func(string) error
	killUser             func(string) error
	setOwnership         func(string, string) error
	createPool           func(int, string, string) (string, error)
	// createPoolWithin (alpha.128) creates the pool within the site's limits.
	createPoolWithin   func(int, string, string, transport.SitePHPLimits) (string, error)
	deletePool         func(int, string) error
	writeFileExclusive func(string, []byte, os.FileMode) error
	applyLayout        func(string, string) error
	applyVhost         func(string, string) error
	// applySiteVhost is the D-031 path: classify, then write only an absent
	// file at creation. Nil falls back to applyVhost (component tests that
	// exercise other stages).
	applySiteVhost func(services.ManagedVhostItem) (transport.SiteFileResult, error)
	removeVhost    func(string) error
	removeAppUnit  func(int) error
	removeAll      func(string) error
	// closeHome makes a deleted site's home root's and closed (0700) right
	// before its account is removed, and removeHome removes the home by the
	// descriptor walk (site_home_close_linux.go, review SF2). Nil skips
	// closeHome; a nil removeHome falls back to removeAll (component tests).
	closeHome  func(string) error
	removeHome func(string) error
	// forgetAccess removes a deleted account's file access (sshd entry,
	// keys, FTP files). Nil skips it (component tests).
	forgetAccess func(string)
	// forgetLogins removes the site's additional FTP logins (alpha.128)
	// before its account: they share its uid and group. Nil skips it.
	forgetLogins func(string) error
	// forgetView takes the account's own file access root away (unit, the
	// attached site folder, the root; docs/FILE-ACCESS-VIEW.md) before the
	// account goes, so no root keeps the group id of an account that is
	// gone. Nil skips it.
	forgetView func(string) error
	// closeSignIn locks the account and takes its line out of the file
	// access record and its FTP logins' passwords away, so that no new
	// SSH, SFTP or FTP session starts, before killUser ends its processes
	// (site_account_close.go, review S6). Nil skips it.
	closeSignIn func(string) error
	// holdAccessGoing refuses access changes for an account a deletion is
	// removing until the returned function is called. Nil skips it.
	holdAccessGoing func(string) func()
	// markHome writes the root-only mark on a home this creation has just
	// made; readHomeMark reads it (site_home_mark.go, D-053). Nil skips them
	// (component tests of other stages).
	markHome     func(string, siteHomeMark) error
	readHomeMark func(string) (siteHomeMark, error)
	// clearAccessLeft takes away a file access root and unit of an account
	// name a new site is about to get (CelikPanel's own unit, a root with
	// nothing attached); what it cannot take away is returned and refuses the
	// site. Nil skips it.
	clearAccessLeft func(string) (string, error)
	// removeStaging removes the site's own kept staging folders in the sites
	// root, by its domain id (site_staging_cleanup_linux.go). Nil skips it.
	removeStaging func(int) error
	// alpha.134 (site_delete_cleanup.go): the account's crontab, the site's
	// web server and traffic logs, its HTTP-01 challenge folder, and the
	// measure of the backups a deletion keeps. Nil skips each (component
	// tests that exercise other stages).
	removeCrontab       func(string) error
	removeSiteLogs      func(string, int) error
	removeChallengeRoot func(int, int) error
	measureBackups      func(int, int) *transport.KeptBackups
	// S4 R2a: the site's slice file (CelikPanel's unchanged one removed, an
	// owner's edit and drop-ins moved aside and returned). Nil skips it.
	removeSiteSlice func(int) ([]string, error)
	// S4 R2b: a new site's task file (its tasks run as timers from the
	// start) and a deleted site's timers and task files. Nil skips each.
	createSiteTasks func(siteID int, domain, username string, slice *transport.SiteSlice) error
	removeSiteTasks func(int) ([]string, error)
	// S4 R2b second fix round: the site accounts' own service managers
	// masked (a new account's written, a deleted account's removed;
	// side_doors_user_manager.go). Nil skips it.
	syncUserManagers func() error
	// 17 Dec 2026 (site_session_limits.go): the site account's sign-in
	// sessions carry the site's limits (a new account's drop-in written from
	// the request's slice; a deleted account's removed). Nil skips it.
	syncSessionLimits func([]transport.SiteSlice)
	// R4a: the site's account in the reach table (site_reach.go): put in
	// after it is made, taken out with its ports after it is deleted. Nil
	// skips it.
	reachAccount func(username string, remove bool) error
	// S4 R2a second fix round (review B4): an earlier installation's slice
	// file and drop-in folder of the new site's id, moved aside together
	// before anything of the new site exists. Nil skips it.
	setAsideSiteSlice func(int) ([]string, error)
	// R3a (2 Dec 2026): a new PHP site's own PHP service
	// (site_php_service.go). perSitePHPHost says whether this host can hold
	// one for the version (code "": it can); nil keeps the shared form
	// (component tests of other stages). writePerSitePHP is the one
	// recoverable operation; removePerSitePHP a deletion's and a rolled-back
	// creation's removal (nil skips it), given the site's account and home
	// (alpha.157 thirteenth fix round: another site's unit at the number is
	// left as it is).
	perSitePHPHost   func(version string) (code, detail string)
	writePerSitePHP  func(perSitePHPRequest) error
	removePerSitePHP func(siteID int, username, home string) ([]string, error)
	// R3a fix round (L-S3, A-M6): a deletion first closes the site for tool
	// steps (site_tool_step.go closeSiteToolSteps); the returned function
	// opens it again when the deletion ends. Nil skips it.
	closeToolSteps func(siteID int) (func(), error)
	// R4a (PostgreSQL peer names, pg_role_names.go): which of the names are
	// roles of a PostgreSQL cluster on this server. A new site whose account
	// is one is refused before anything is made. Nil skips it (component
	// tests); the Agent's own operations always set it.
	databaseRoles func([]string) transport.PostgreSQLRoleNamesResponse
	// apache (D-055, A1a): the site's file is Apache's. Its traffic log is
	// not written yet (A1b), so the creation item carries none.
	apache bool
}

// resolvedSiteLifecycleOpsFor is resolvedSiteLifecycleOps with the site's
// file written and removed by the web server the site is recorded on (D-055,
// A1a): nginx's adapter for "" and "nginx", exactly as before; Apache's for
// "apache"; a coded refusal when the record names a web server that cannot
// write the site here. Component tests' own operations are kept as they are.
func (a *Agent) resolvedSiteLifecycleOpsFor(webServer string) (siteLifecycleOps, error) {
	web, _, err := a.webServerFor(webServer)
	if err != nil {
		return siteLifecycleOps{}, err
	}
	ops := a.resolvedSiteLifecycleOps()
	if a.siteOps == nil && isApache(web) {
		bindSiteWebServer(&ops, web)
		ops.apache = true
	}
	return ops, nil
}

// logSiteKeyPairForAdministrator puts what and where of a removal refused
// for another site's certificate in the Agent's log, for the server's
// administrator (A1b fix round 1, review B R1): the removal's own answer
// names no other site.
func logSiteKeyPairForAdministrator(domain string, err error) {
	if detail := services.SiteKeyPairAdministratorDetail(err); detail != "" {
		log.Printf("DeleteSite %s: %s", domain, detail)
	}
}

// bindSiteWebServer makes the web server's adapter write and remove the
// site's file (web_server.go).
func bindSiteWebServer(ops *siteLifecycleOps, web webServerAdapter) {
	ops.applyVhost = web.ApplyVhost
	ops.applySiteVhost = web.ApplyManagedVhost
	ops.removeVhost = func(domain string) error {
		backup, err := web.RemoveSiteVhost(domain)
		if backup != "" {
			log.Printf("DeleteSite %s: the vhost was not CelikPanel's unchanged text; a copy is kept as %s", domain, backup)
		}
		logSiteKeyPairForAdministrator(domain, err)
		return err
	}
}

func (a *Agent) resolvedSiteLifecycleOps() siteLifecycleOps {
	if a.siteOps != nil {
		return *a.siteOps
	}
	web, _ := a.webServer()
	return siteLifecycleOps{
		prepareHostingRoot:   prepareHostingRoot,
		prepareChallengeRoot: prepareValidatedVhostChallengeRoot,
		pathExists: func(path string) (bool, error) {
			_, err := os.Lstat(path)
			if err == nil {
				return true, nil
			}
			if os.IsNotExist(err) {
				return false, nil
			}
			return false, err
		},
		mkdirAll:   os.MkdirAll,
		lookupUser: user.Lookup,
		// R4b: the account's filtered /etc/passwd and /etc/group follow it
		// (site_account_view.go): written once it exists, removed once it is
		// gone. A failure here is logged; the first unit of the site that needs
		// them writes them again or refuses plainly.
		createUser: func(username, home, password string) (bool, error) {
			made, err := a.userManager.CreateUser(username, home, password)
			if err == nil {
				if verr := prepareSiteAccountView(username); verr != nil {
					log.Printf("site account view of %s: %v", username, verr)
				}
			}
			// R7: useradd replaced /etc/passwd and /etc/group (also when it
			// failed late): every running site unit gets its own copies back
			// before the site's creation answers (site_account_view_repair.go).
			repairAccountViews("site account created")
			return made, err
		},
		deleteUser: func(username string) error {
			err := a.userManager.DeleteUser(username)
			// R7: the same after userdel.
			defer repairAccountViews("site account deleted")
			if err != nil {
				return err
			}
			if verr := removeSiteAccountView(username); verr != nil {
				log.Printf("site account view of %s: %v", username, verr)
			}
			return nil
		},
		setOwnership:     a.userManager.SetOwnership,
		createPool:       a.phpManager.CreatePool,
		createPoolWithin: a.phpManager.CreatePoolWithin,
		deletePool:       a.phpManager.DeletePool,
		writeFileExclusive: func(path string, content []byte, mode os.FileMode) error {
			file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
			if err != nil {
				return err
			}
			if _, err := file.Write(content); err != nil {
				_ = file.Close()
				_ = os.Remove(path)
				return err
			}
			if err := file.Sync(); err != nil {
				_ = file.Close()
				_ = os.Remove(path)
				return err
			}
			return file.Close()
		},
		removeSiteSlice:   removeSiteSlice,
		setAsideSiteSlice: setAsideEarlierSiteSlice,
		databaseRoles:     readPGRoleNames,
		createSiteTasks:   createSiteTasks,
		removeSiteTasks:   removeSiteTasks,
		syncUserManagers:  syncSiteUserManagers,
		syncSessionLimits: func(slices []transport.SiteSlice) { syncSiteSessionLimits(slices) },
		reachAccount:      reachSiteAccount,
		applyLayout:       applyHostingLayout,
		// The web server's adapter writes and removes the site's file
		// (web_server.go).
		applyVhost:     web.ApplyVhost,
		applySiteVhost: web.ApplyManagedVhost,
		removeVhost: func(domain string) error {
			backup, err := web.RemoveSiteVhost(domain)
			if backup != "" {
				log.Printf("DeleteSite %s: the vhost was not CelikPanel's unchanged text; a copy is kept as %s", domain, backup)
			}
			logSiteKeyPairForAdministrator(domain, err)
			return err
		},
		removeAppUnit: func(siteID int) error {
			var response AppApplyResponse
			if err := a.RemoveAppUnit(&AppControlRequest{SiteID: siteID}, &response); err != nil {
				return err
			}
			if response.Error != "" {
				return errors.New(response.Error)
			}
			return nil
		},
		// Every process of the account's uid, ended and proved gone
		// (site_account_close.go, review S6).
		killUser:            endSiteAccountProcesses,
		removeAll:           os.RemoveAll,
		closeHome:           closeSiteHomeToRoot,
		removeHome:          removeSiteHomeByWalk,
		forgetAccess:        forgetFileAccessAccount,
		forgetLogins:        forgetFTPLoginsOfSite,
		forgetView:          forgetFileAccessView,
		closeSignIn:         closeSiteAccountSignIn,
		holdAccessGoing:     holdFileAccessGoing,
		markHome:            writeSiteHomeMark,
		readHomeMark:        readSiteHomeMark,
		clearAccessLeft:     clearFileAccessLeftOf,
		removeStaging:       removeSiteStagingFolders,
		removeCrontab:       removeSiteCrontab,
		removeSiteLogs:      removeSiteLogs,
		removeChallengeRoot: removeSiteChallengeRoot,
		measureBackups:      measureKeptBackups,
		removePerSitePHP:    removePerSitePHPService,
		closeToolSteps:      closeSiteToolSteps,
		perSitePHPHost: func(version string) (string, string) {
			ctx, cancel := context.WithTimeout(context.Background(), perSitePHPCallTimeout)
			defer cancel()
			return perSitePHPHostRefusal(ctx, version)
		},
		// R3a sixth fix round (SF-1): under the security emergency lock's
		// mutex, a version it holds refused.
		writePerSitePHP: createPerSitePHPService,
	}
}

type siteLifecycleFailure struct {
	step string
	err  error
}

func logSiteLifecycleFailures(action, domain string, failures []siteLifecycleFailure) {
	for _, failure := range failures {
		log.Printf("%s %s: %s: %v", action, domain, failure.step, failure.err)
	}
}

func unknownSiteUser(err error) bool {
	var unknown user.UnknownUserError
	return errors.As(err, &unknown)
}

func removeSiteUser(
	ops siteLifecycleOps,
	username, expectedHome string,
) error {
	account, err := ops.lookupUser(username)
	if err != nil {
		if unknownSiteUser(err) {
			return nil
		}
		return fmt.Errorf("lookup user: %w", err)
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil || uid < 1000 {
		return fmt.Errorf("refusing non-tenant uid %q", account.Uid)
	}
	if filepath.Clean(account.HomeDir) != expectedHome {
		return fmt.Errorf("refusing user whose home does not match the immutable site home")
	}
	if err := ops.killUser(username); err != nil {
		return fmt.Errorf("stop site processes: %w", err)
	}
	if err := ops.deleteUser(username); err != nil {
		return fmt.Errorf("delete site user: %w", err)
	}
	return nil
}

// siteAccountGoneNow reads the account again after its removal reported a
// failure: true only when no account has the name any more (a lookup that
// fails for another reason is not "gone").
func siteAccountGoneNow(ops siteLifecycleOps, username string) bool {
	_, err := ops.lookupUser(username)
	return err != nil && unknownSiteUser(err)
}

// siteAccountState is what the account named for a site is, proved from
// its home (security release, 20 November 2026).
type siteAccountState int

const (
	// siteAccountAbsent: no account has the name (any more).
	siteAccountAbsent siteAccountState = iota
	// siteAccountThisSite: a tenant account whose home is this site's.
	siteAccountThisSite
	// siteAccountOtherSite: a tenant account whose home is ANOTHER site's
	// immutable home: two domain names derived the same account name.
	siteAccountOtherSite
	// siteAccountForeign: a system account, or one with a home outside the
	// hosting tree; never acted on.
	siteAccountForeign
)

// classifySiteAccount proves, the way cronTenantUser does, whose account
// username is before anything keyed by that name is done.
func classifySiteAccount(ops siteLifecycleOps, username, siteHome string) (siteAccountState, error) {
	account, err := ops.lookupUser(username)
	if err != nil {
		if unknownSiteUser(err) {
			return siteAccountAbsent, nil
		}
		return siteAccountForeign, fmt.Errorf("lookup user: %w", err)
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil || uid < 1000 {
		return siteAccountForeign, nil
	}
	home := filepath.Clean(account.HomeDir)
	if home == siteHome {
		return siteAccountThisSite, nil
	}
	if hostingpath.InSitesTree(home) {
		return siteAccountOtherSite, nil
	}
	return siteAccountForeign, nil
}

func (a *Agent) validatedCreateSiteRequest(
	req transport.CreateSiteRequest,
) (
	transport.CreateSiteRequest,
	*ApplyVhostRequest,
	services.RenderedVhost,
	error,
) {
	if req.SiteID <= 0 {
		return transport.CreateSiteRequest{}, nil, services.RenderedVhost{},
			fmt.Errorf("a positive site identity is required")
	}
	if req.SubscriptionID <= 0 || req.DomainID <= 0 {
		return transport.CreateSiteRequest{}, nil, services.RenderedVhost{},
			fmt.Errorf("the immutable site identity is invalid")
	}
	// The name must already be canonical: it names the site's home and is
	// never repaired here (hostingpath.ErrSiteName).
	domain, err := hostname.CanonicalFQDN(req.Domain)
	if err != nil || domain != req.Domain {
		return transport.CreateSiteRequest{}, nil, services.RenderedVhost{},
			fmt.Errorf("a valid canonical domain is required")
	}
	if err := hostingpath.ValidateDocumentRoot(req.DocumentRoot, req.Domain); err != nil {
		return transport.CreateSiteRequest{}, nil, services.RenderedVhost{},
			fmt.Errorf("refusing a document root outside the site's home")
	}
	if req.Username != services.SiteUsername(domain) {
		return transport.CreateSiteRequest{}, nil, services.RenderedVhost{},
			fmt.Errorf("the system user does not match the immutable site identity")
	}
	if strings.TrimSpace(req.Password) == "" {
		return transport.CreateSiteRequest{}, nil, services.RenderedVhost{},
			fmt.Errorf("a site password is required")
	}
	if strings.TrimSpace(req.TempDomain) != "" {
		tempDomain, canonicalErr := hostname.CanonicalFQDN(req.TempDomain)
		if canonicalErr != nil {
			return transport.CreateSiteRequest{}, nil, services.RenderedVhost{},
				fmt.Errorf("temporary domain is invalid")
		}
		req.TempDomain = tempDomain
	}

	req.ProjectType = strings.ToLower(strings.TrimSpace(req.ProjectType))
	if req.ProjectType == "" {
		req.ProjectType = "php"
	}
	// 19 December 2026: a forwarding site is created as one directly (Add
	// domain's third choice). It is made like a static site, folder and
	// placeholder page included, so that its hosting type can later become a
	// website; only its web server file forwards. Its target is checked
	// below by the render's own validation (validatedVhostData).
	if req.ProjectType != "php" && req.ProjectType != "static" && req.ProjectType != "forwarding" {
		return transport.CreateSiteRequest{}, nil, services.RenderedVhost{},
			fmt.Errorf("unsupported site creation project type")
	}
	if req.ProjectType != "forwarding" {
		req.ForwardTo, req.ForwardCode = "", 0
	} else if req.ForwardCode != 301 && req.ForwardCode != 302 {
		return transport.CreateSiteRequest{}, nil, services.RenderedVhost{},
			fmt.Errorf("a forwarding site's kind must be 301 or 302")
	}

	phpSocket := ""
	if req.ProjectType == "php" {
		if err := services.ValidatePHPVersion(req.PHPVersion); err != nil {
			return transport.CreateSiteRequest{}, nil, services.RenderedVhost{}, err
		}
		// The socket is the one the pool is written with, on this host's
		// own PHP-FPM layout (services.PHPFPMSocketPath).
		phpSocket = services.PHPFPMSocketPath(
			req.PHPVersion,
			fmt.Sprintf("site%d", req.SiteID),
		)
	}
	vhostReq := &ApplyVhostRequest{
		ExpectedBuildCommit: req.ExpectedBuildCommit,
		SiteID:              req.SiteID,
		SubscriptionID:      req.SubscriptionID,
		DomainID:            req.DomainID,
		Domain:              req.Domain,
		TempDomain:          req.TempDomain,
		DocumentRoot:        req.DocumentRoot,
		PHPSocket:           phpSocket,
		SSLType:             "none",
		ProjectType:         req.ProjectType,
		ForwardTo:           req.ForwardTo,
		ForwardCode:         req.ForwardCode,
		FileTrigger:         transport.SiteFileTriggerCreate,
		WebServer:           req.WebServer,
	}
	if len(req.ServerNames) > 0 {
		// The Panel's managed host names: the creation vhost is then the
		// same text the next start and every save render (D-031, set8).
		vhostReq.ServerNames = req.ServerNames
		vhostReq.TempDomain = ""
	}
	rendered, err := a.renderValidatedVhost(vhostReq)
	if err != nil {
		return transport.CreateSiteRequest{}, nil, services.RenderedVhost{},
			fmt.Errorf("invalid site vhost request: %w", err)
	}
	return req, vhostReq, rendered, nil
}

func rollbackCreateSite(
	ops siteLifecycleOps,
	req transport.CreateSiteRequest,
	siteHome string,
	poolMayExist, userMayExist, homeMayExist, phpServiceMayExist, reachMayExist bool,
) []siteLifecycleFailure {
	var failures []siteLifecycleFailure
	// R3a: the site's own PHP service goes first: it runs as the account and
	// in the home that go next.
	if phpServiceMayExist && ops.removePerSitePHP != nil {
		if _, err := ops.removePerSitePHP(req.SiteID, req.Username, siteHome); err != nil {
			failures = append(failures, siteLifecycleFailure{"PHP service rollback", err})
			// Never under a running service: the account and the files stay,
			// and the Panel's deletion of the half-made site removes them
			// once the service is gone.
			return failures
		}
	}
	// R4a second fix round (M-8): the account's reach entry goes by its
	// name before the account itself (its uid may be reused); after the
	// site's own PHP service, which runs as that account and stays inside
	// the table until it is gone.
	if reachMayExist && ops.reachAccount != nil {
		if err := ops.reachAccount(req.Username, true); err != nil {
			failures = append(failures, siteLifecycleFailure{"reach table rollback", err})
		}
	}
	if poolMayExist {
		if err := ops.deletePool(req.SiteID, req.PHPVersion); err != nil {
			failures = append(failures, siteLifecycleFailure{"PHP-FPM pool rollback", err})
		}
	}
	if userMayExist {
		if err := removeSiteUser(ops, req.Username, siteHome); err != nil {
			failures = append(failures, siteLifecycleFailure{"system user rollback", err})
		}
	}
	if homeMayExist {
		if err := ops.removeAll(siteHome); err != nil {
			failures = append(failures, siteLifecycleFailure{"site files rollback", err})
		}
	}
	return failures
}

func failCreateSite(
	reply *transport.CreateSiteResponse,
	domain, stage string,
	cause error,
	rollbackFailures []siteLifecycleFailure,
) {
	reply.Success = false
	reply.ErrorMessage = "site provisioning failed during " + stage
	log.Printf("CreateSite %s: %s: %v", domain, stage, cause)
	if len(rollbackFailures) > 0 {
		reply.ErrorMessage += "; automatic rollback is incomplete"
		logSiteLifecycleFailures("CreateSite rollback", domain, rollbackFailures)
	}
}

// CreateSite handles site creation with all privileged operations
func (a *Agent) CreateSite(req transport.CreateSiteRequest, reply *transport.CreateSiteResponse) error {
	mutationMu := siteMutationMutex(req.SiteID)
	mutationMu.Lock()
	defer mutationMu.Unlock()

	if err := requireExpectedBuildCommit(
		req.ExpectedBuildCommit,
		"creating a site",
	); err != nil {
		reply.ErrorMessage = err.Error()
		return nil
	}
	// The request itself first (nothing is read on the server): its name,
	// folder, account, document root and creation identity.
	req, vhostReq, rendered, err := a.validatedCreateSiteRequest(req)
	if err != nil {
		reply.ErrorMessage = err.Error()
		return nil
	}
	// Second review B1: a role name CelikPanel itself makes in PostgreSQL is
	// never a site's account, PostgreSQL installed or not (the role can be
	// made after the site). Refused before anything is read or made.
	if transport.PostgreSQLRoleNameKept(req.Username) {
		log.Printf("CreateSite %s: refused: the account %s is kept for CelikPanel's own PostgreSQL account", req.Domain, req.Username)
		reply.Success = false
		reply.ErrorCode = transport.SiteAccountNameKept
		reply.ErrorMessage = "site provisioning refused: the site's system account would have the name of CelikPanel's own PostgreSQL account"
		return nil
	}
	// The creation's own identity (D-053): written into the home's mark, so
	// that a compensation removes only what this request made.
	if !validCreationIdentity(req.CreationID) {
		reply.ErrorMessage = "a creation identity is required"
		return nil
	}
	siteHome, err := hostingpath.SiteHome(req.Domain)
	if err != nil {
		reply.ErrorMessage = "the site's domain name cannot name its folder"
		return nil
	}
	identityMu := siteUsernameMutex(req.Username)
	identityMu.Lock()
	defer identityMu.Unlock()

	// Then whether anything of that name is already on the server (14
	// December 2026, review B-S5), before every refusal that reads the server
	// (PHP form, file access leftovers, PostgreSQL roles, hosting root), so
	// that "something of that name is already there" is always the typed
	// answer and never hidden behind another one.
	ops, err := a.resolvedSiteLifecycleOpsFor(req.WebServer)
	if err != nil {
		// D-055 (A1a): the site's recorded web server cannot write it here;
		// nothing was made.
		failCreateSite(reply, req.Domain, "site web server", err, nil)
		var choice *webServerChoiceError
		var feature *services.WebServerFeatureRefusedError
		switch {
		case errors.As(err, &choice):
			reply.ErrorCode = choice.Code
		case errors.As(err, &feature):
			reply.ErrorCode = transport.SiteWebServerFeatureRefused
		}
		return nil
	}
	if exists, statErr := ops.pathExists(siteHome); statErr != nil {
		failCreateSite(reply, req.Domain, "site identity preflight", statErr, nil)
		return nil
	} else if exists {
		// A site's folder is named after its domain, so a domain deleted and
		// added again meets the same folder: while anything of the earlier
		// site's folder is still there, nothing is made (its files never pass
		// to the new site, whoever adds the name).
		reply.ErrorMessage = "site provisioning refused because the folder of an earlier site with this name is still on the server"
		reply.ErrorCode = transport.SiteFolderExists
		reply.ErrorDetail = siteHome
		return nil
	}
	if account, lookupErr := ops.lookupUser(req.Username); lookupErr == nil {
		log.Printf(
			"CreateSite %s: refusing existing user %q (uid %s, home %q)",
			req.Domain,
			req.Username,
			account.Uid,
			account.HomeDir,
		)
		reply.ErrorMessage = "site provisioning refused because its system user already exists"
		// Nothing was made; the account may be another site's, so the Panel
		// must not compensate with a deletion keyed by its name.
		reply.ErrorCode = transport.SiteIdentityExists
		return nil
	} else if !unknownSiteUser(lookupErr) {
		failCreateSite(reply, req.Domain, "site identity preflight", lookupErr, nil)
		return nil
	}
	// R3a: which form the new PHP site's PHP gets, decided before anything
	// is made (a read). Its own service wherever this host can hold one; its
	// vhost is rendered with that service's socket.
	perSitePHP, refusal := createSitePHPForm(ops, req, vhostReq)
	if refusal != nil {
		refuseCreateSitePHPService(reply, req.Domain, "PHP service preflight", refusal, nil)
		return nil
	}
	if perSitePHP {
		if rendered, err = a.renderValidatedVhost(vhostReq); err != nil {
			reply.ErrorMessage = fmt.Sprintf("invalid site vhost request: %v", err)
			return nil
		}
	}
	// 14 December 2026 (reviews A-M2 c, B-M1): a file access root and unit
	// of this account's name left by an earlier site are taken away before
	// the account is made: CelikPanel's own unit and a root that holds no
	// mount go; a unit the owner changed, or a root with something attached,
	// refuses the site and the administrator reads what is in the way.
	if ops.clearAccessLeft != nil {
		if inTheWay, err := ops.clearAccessLeft(req.Username); err != nil {
			log.Printf("CreateSite %s: refused: a file access leftover of %s is in the way: %v", req.Domain, req.Username, err)
			reply.Success = false
			reply.ErrorCode = transport.SiteAccessLeft
			reply.ErrorDetail = inTheWay
			reply.ErrorMessage = "site provisioning refused: a file access unit or folder of the site's account name that CelikPanel does not remove is on the server"
			return nil
		}
	}
	// R4a (PostgreSQL peer names): the account must not be the name of a
	// PostgreSQL role on this server, or the site's code would sign in as
	// that role over the local socket without a password. Checked and kept
	// apart from a new database user's check until the account exists
	// (accountRoleNamesMu); refused before anything is made.
	releaseAccountName := func() {}
	if ops.databaseRoles != nil {
		accountRoleNamesMu.Lock()
		held := true
		releaseAccountName = func() {
			if held {
				held = false
				accountRoleNamesMu.Unlock()
			}
		}
		defer releaseAccountName()
		if code, detail := siteAccountRoleRefusal(ops.databaseRoles([]string{req.Username}), req.Username); code != "" {
			log.Printf("CreateSite %s: refused: the account %s: %s (%s)", req.Domain, req.Username, code, detail)
			reply.Success = false
			reply.ErrorCode = code
			reply.ErrorDetail = detail
			reply.ErrorMessage = "site provisioning refused: a PostgreSQL role of this server has the name of the site's system account"
			if code == transport.SiteAccountDatabaseRolesUnread {
				reply.ErrorMessage = "site provisioning refused: the PostgreSQL roles of this server could not be read to check the site's system account name"
			}
			return nil
		}
	}
	// S4 R2a: nothing of this site exists yet (its home and account are
	// new), so a limits file or drop-in folder of its id that the Agent's
	// ledger does not know is an earlier installation's: moved aside, never
	// inherited (site_slices.go). Where such a file is there and could not
	// be classified or moved aside, the site is refused here with the file
	// and the reason (third fix round), before anything of it is made: the
	// new customer's site never starts with an earlier site's limits.
	if ops.setAsideSiteSlice != nil {
		if _, err := ops.setAsideSiteSlice(req.SiteID); err != nil {
			log.Printf("CreateSite %s: refused: an earlier site's limits file is in the way: %v", req.Domain, err)
			reply.Success = false
			reply.ErrorMessage = "site provisioning refused: an earlier site's limits file of the same number is on the server and could not be set aside"
			reply.ErrorCode = transport.SiteConfigExists
			reply.ErrorDetail = err.Error()
			return nil
		}
	}
	// The web server and the site users must be able to reach the hosting
	// base. An owner's directory that blocks them refuses the site here,
	// before any change; missing parents are created at 0755 root:root.
	// Web sunucusu ve site kullanıcıları barındırma köküne ulaşabilmeli.
	// Onları engelleyen bir sahip dizini siteyi burada, hiçbir değişiklikten
	// önce reddeder; eksik üst dizinler 0755 root:root oluşturulur.
	if ops.prepareHostingRoot != nil {
		block, err := ops.prepareHostingRoot()
		if err != nil {
			failCreateSite(reply, req.Domain, "hosting root preparation", err, nil)
			return nil
		}
		if block != nil {
			reply.Success = false
			reply.ErrorCode = transport.HostingRootNotTraversable
			reply.HostingRoot = hostingRootTransportBlock(block)
			reply.ErrorMessage = hostingRootRefusal(block)
			log.Printf("CreateSite %s: %s", req.Domain, reply.ErrorMessage)
			return nil
		}
	}
	if err := ops.prepareChallengeRoot(vhostReq); err != nil {
		failCreateSite(reply, req.Domain, "ACME challenge preparation", err, nil)
		return nil
	}

	homeMayExist := false
	userMayExist := false
	poolMayExist := false
	phpServiceMayExist := false
	reachMayExist := false
	rollback := func() []siteLifecycleFailure {
		return rollbackCreateSite(
			ops,
			req,
			siteHome,
			poolMayExist,
			userMayExist,
			homeMayExist,
			phpServiceMayExist,
			reachMayExist,
		)
	}
	fail := func(stage string, cause error) {
		failCreateSite(reply, req.Domain, stage, cause, rollback())
	}

	// 1. Create directory structure: the home, its root-only mark (D-053,
	// site_home_mark.go) before anything else is made in it, then the web
	// folder. A file system that refuses the mark refuses the site: the
	// just-made empty home is taken away again by the rollback.
	homeMayExist = true
	if err := ops.mkdirAll(siteHome, 0o750); err != nil {
		fail("site home creation", err)
		return nil
	}
	if ops.markHome != nil {
		if err := ops.markHome(siteHome, siteHomeMark{DomainID: req.DomainID, Creation: req.CreationID}); err != nil {
			fail("site home mark", err)
			reply.ErrorCode = transport.SiteHomeMarkRefused
			return nil
		}
	}
	err = ops.mkdirAll(req.DocumentRoot, 0o750)
	if err != nil {
		fail("document root creation", err)
		return nil
	}

	// 2. Create Linux user
	userMayExist, err = ops.createUser(req.Username, siteHome, req.Password)
	releaseAccountName()
	if err != nil {
		fail("system user creation", err)
		return nil
	}

	// 2b. R4a second fix round (M-8): the new account is in the reach table
	// right after it exists, before anything can run the site's code (its
	// PHP-FPM pool, its files, its web server entry). While the table is
	// loaded a failure refuses the site: the steps above are taken back
	// (fail's rollback: the entry, the account, the files). With no table
	// loaded the record keeps it and the next load holds it.
	if ops.reachAccount != nil {
		reachMayExist = true
		if err := ops.reachAccount(req.Username, false); err != nil {
			fail("reach table entry", err)
			reply.ErrorCode = transport.SiteReachRefused
			return nil
		}
	}

	// 3. Set ownership
	if err := ops.setOwnership(siteHome, req.Username); err != nil {
		fail("site ownership", err)
		return nil
	}

	// 4. Create PHP-FPM pool — php sites only. The error is actionable: on a
	// minimal server PHP may simply not be installed, and the operator must
	// hear "install it or pick another type", not a bare path error.
	// 4. PHP-FPM havuzu — yalnız php siteleri. Hata eyleme dönüktür: minimal
	// bir sunucuda PHP hiç kurulu olmayabilir; operatör çıplak bir yol hatası
	// değil "kur ya da başka tip seç" duymalı.
	// R3a: a site that gets its own PHP service gets no pool here; its
	// service is written after the file layout (step 6).
	socket := ""
	if req.ProjectType == "php" && !perSitePHP {
		poolMayExist = true
		if ops.createPoolWithin != nil && req.PHPLimits.Known {
			socket, err = ops.createPoolWithin(req.SiteID, req.Username, req.PHPVersion, req.PHPLimits)
		} else {
			socket, err = ops.createPool(req.SiteID, req.Username, req.PHPVersion)
		}
		if err != nil {
			fail("PHP-FPM pool creation", err)
			return nil
		}
	}
	if !perSitePHP && socket != vhostReq.PHPSocket {
		fail(
			"PHP-FPM socket verification",
			errors.New("generated socket did not match the immutable site identity"),
		)
		return nil
	}

	// 5. Create the placeholder page. Deliberately NOT phpinfo(): that leaks
	// paths, modules and settings to anyone who finds the fresh site. For php
	// sites the tiny PHP expression still proves PHP execution end-to-end;
	// static sites get plain HTML (no PHP anywhere in their path).
	// 5. Yer tutucu sayfayı oluştur. Bilerek phpinfo() DEĞİL: o, taze siteyi
	// bulan herkese yolları, modülleri ve ayarları sızdırır. php sitelerinde
	// küçük PHP ifadesi PHP'nin uçtan uca çalıştığını yine de kanıtlar; statik
	// siteler düz HTML alır (yollarında hiç PHP yok).
	// A forwarding site gets the static site's page: its folder is the one
	// "add as a website, then forward" leaves (19 December 2026).
	placeholderType := req.ProjectType
	if placeholderType == "forwarding" {
		placeholderType = "static"
	}
	placeholderName, indexContent := celikPanelSitePlaceholder(req.Domain, placeholderType)
	placeholderPath := filepath.Join(req.DocumentRoot, placeholderName)
	if err := ops.writeFileExclusive(placeholderPath, indexContent, 0o640); err != nil {
		fail("placeholder creation", err)
		return nil
	}
	if err := ops.setOwnership(placeholderPath, req.Username); err != nil {
		fail("placeholder ownership", err)
		return nil
	}

	// 5b. Hosting permission layout: web-server group access, setgid
	// docroot, traverse-only parents — after the placeholder exists so file
	// modes are covered too. Best-effort in dev where the agent is not
	// root; in production a failure surfaces as the site not serving and
	// the log line makes it diagnosable.
	// 5b. Barındırma izin düzeni: web sunucusu grubuna erişim, setgid
	// docroot, yalnız-geçişli üst dizinler — dosya kipleri de kapsansın
	// diye yer tutucu oluştuktan sonra. Agent'ın root olmadığı dev'de
	// en-iyi-çaba; üretimde hata sitenin yayınlanmaması olarak görünür ve
	// günlük satırı teşhis ettirir.
	if err := ops.applyLayout(req.DocumentRoot, req.Username); err != nil {
		fail("hosting permission layout", err)
		return nil
	}

	// 6. R3a: the site's own PHP service, once its home, account and file
	// layout are final (the sandbox helper checks that home at every start):
	// written, started and proven to answer on its socket before the vhost
	// names that socket (step 7). The operation takes back what it wrote when
	// it fails; what it could not take back is removed by the rollback,
	// before the account and the home.
	// 6. Sitenin kendi PHP hizmeti: yazılır, başlatılır ve soketinde yanıt
	// verdiği kanıtlanır; sanal konak soketi ancak bundan sonra adlandırır.
	if perSitePHP {
		phpServiceMayExist = true
		err := ops.writePerSitePHP(perSitePHPRequest{
			SiteID: req.SiteID, Username: req.Username, Version: req.PHPVersion,
			Home: siteHome, Limits: req.PHPLimits, Slice: req.Slice,
		})
		if err != nil {
			var failed *perSitePHPError
			if errors.As(err, &failed) && failed.Undone {
				phpServiceMayExist = false
			}
			refuseCreateSitePHPService(reply, req.Domain, "PHP service", err, rollback())
			return nil
		}
		socket = vhostReq.PHPSocket
	}

	reply.NginxConfig = rendered.Config

	// 7. Apply, validate and reload as one serialized transaction. The safe
	// API restores and reactivates the previous vhost on every failure.
	// D-031: the file is classified first. A file at the site's path that is
	// not CelikPanel's unchanged text (an owner's own vhost with this name)
	// is kept and the site is not created.
	if ops.applySiteVhost != nil {
		// The challenge root was prepared and checked against the site's
		// identity above; the Panel's challenge file is written with the vhost
		// (D-031 step 1b), and its directory created 0755.
		challengeRoot, _ := hostingpath.ACMEChallengeRoot(vhostReq.SubscriptionID, vhostReq.DomainID)
		item := services.ManagedVhostItem{
			Domain:            rendered.Domain,
			Body:              rendered.Config,
			Trigger:           transport.SiteFileTriggerCreate,
			ACMEChallengeRoot: challengeRoot,
			TrafficLog:        &services.TrafficLogItem{DomainID: vhostReq.DomainID, Counted: true},
		}
		if ops.apache {
			// Not written for Apache yet (A1b): the site's traffic is not
			// counted against its monthly limit until then (vhost_rpc.go,
			// managedVhostItem; review 1, R3).
			item.TrafficLog = nil
		}
		result, applyErr := ops.applySiteVhost(item)
		reply.SiteFile = &result
		reply.NginxConfig = services.SealManagedText(rendered.Config)
		err = applyErr
		if err == nil && !siteFileOutcomeApplied(result.Outcome) {
			fail("nginx vhost activation", errors.New(siteFileHeldMessage(rendered.Domain, result)))
			reply.ErrorCode = transport.SiteConfigExists
			if result.State == transport.SiteFileUnreadable {
				reply.ErrorDetail = result.Path + " (" + result.Reason + ")"
			} else {
				reply.ErrorDetail = result.Path
			}
			return nil
		}
	} else {
		err = ops.applyVhost(rendered.Domain, rendered.Config)
	}
	if err != nil {
		fail("nginx vhost activation", err)
		// nginx read the configuration with this vhost in it and refused it,
		// and the vhost was put back as it was. That is said as what it is,
		// with nginx's own line, instead of a bare failure (12 Oct 2026;
		// measured on Arch: `500 INTERNAL`). Only when the vhost's own inverse
		// ran to the end; whether the other parts were removed is the Panel's
		// to establish (it asks for the site's deletion and reads the answer).
		// nginx bu sanal konağı içeren yapılandırmayı okudu ve reddetti; sanal
		// konak eski haline getirildi. Çıplak bir hata yerine bu söylenir.
		var refused *services.NginxConfigRefusedError
		var restored *services.VhostRestoredError
		// Only when nginx was reloaded with the configuration it had before
		// (set12: a put-back whose nginx -t refused it elsewhere is not
		// reloaded, and the sentence of this code would not hold).
		var refusedApache *services.ApacheConfigRefusedError
		if errors.As(err, &refusedApache) && errors.As(err, &restored) && restored.Reloaded() {
			reply.ErrorCode = transport.WebServerRefusedConfig
			line := []rune(refusedApache.FirstLine())
			if len(line) > 300 {
				line = line[:300]
			}
			reply.ErrorDetail = string(line)
		} else if errors.As(err, &refused) && errors.As(err, &restored) && restored.Reloaded() {
			reply.ErrorCode = transport.WebServerRefusedConfig
			line := []rune(refused.FirstLine())
			if len(line) > 300 {
				line = line[:300]
			}
			reply.ErrorDetail = string(line)
		}
		return nil
	}

	reply.PHPSocket = socket
	reply.Success = true
	// S4 R2b: a new site runs its tasks as timers in its limits from the
	// start (its empty task file). A failure here leaves it in cron, as
	// before; it is logged and the administrator's move takes it later.
	if ops.createSiteTasks != nil {
		if err := ops.createSiteTasks(req.SiteID, req.Domain, req.Username, req.Slice); err != nil {
			log.Printf("CreateSite %s: the task file was not written (the site keeps cron until it is moved): %v", req.Domain, err)
		}
	}
	// Second fix round: the account's own service manager does not start at
	// an SFTP login; a failure is logged and shown by the side doors step
	// after the next Panel start, which writes it again.
	if ops.syncUserManagers != nil {
		if err := ops.syncUserManagers(); err != nil {
			log.Printf("CreateSite %s: %v", req.Domain, err)
		}
	}
	// 17 Dec 2026: the account's SSH and SFTP sessions carry the site's
	// limits from its first sign-in (logged where not; the side doors step
	// after the next Panel start writes it again).
	if ops.syncSessionLimits != nil && req.Slice != nil {
		ops.syncSessionLimits([]transport.SiteSlice{*req.Slice})
	}
	return nil
}

type DeleteSiteRequest = transport.DeleteSiteRequest
type DeleteSiteResponse = transport.DeleteSiteResponse

// DeleteSite tears down everything CreateSite built: app unit, vhost, PHP
// pool, system user and files. Idempotent — already-gone pieces are fine, so
// a half-failed delete can be retried. Because this runs as root, the paths
// and the user are strictly validated first: only site homes under the
// hosting base and only non-system users can be removed.
// DeleteSite, CreateSite'ın kurduğu her şeyi söker: uygulama unit'i, vhost,
// PHP havuzu, sistem kullanıcısı ve dosyalar. Idempotenttir — zaten olmayan
// parçalar sorun değildir; yarım kalmış silme yeniden denenebilir. Root
// olarak çalıştığı için önce yol ve kullanıcı sıkıca doğrulanır: yalnız
// barındırma kökü altındaki site dizinleri ve yalnız sistem-dışı
// kullanıcılar silinebilir.
func (a *Agent) DeleteSite(req *DeleteSiteRequest, resp *DeleteSiteResponse) error {
	if req == nil {
		resp.Error = "delete site request is required"
		return nil
	}
	// The deletion holds the domain id's lock alone, first and before any
	// other lock: no proved step of this site runs while it does
	// (site_step_proof.go). Review SF6 (14 December 2026): it never waits
	// behind a step that runs. A check tries once; a deletion tries for a
	// few seconds. When a step of the site still runs, nothing was changed
	// and the answer says so, typed; the person deletes again when that step
	// has finished. The site's mutex below is keyed by the site's id, which is
	// another number than the domain's (sites.id and domains.id are two
	// tables' keys).
	if req.DomainID > 0 {
		wait := siteDeletionLockWait
		if req.CheckOnly {
			wait = 0
		}
		unlock, ok := lockSiteForDeletion(req.DomainID, wait)
		if !ok {
			log.Printf("DeleteSite %s: not deleted: a step of the site still runs; nothing was changed", req.Domain)
			resp.Success = false
			resp.NotDeleted = transport.SiteNotDeletedStepRunning
			resp.Error = "site not deleted: a step of the site still runs (for example a restore, an update or a scan); nothing was changed"
			return nil
		}
		defer unlock()
	}
	mutationMu := siteMutationMutex(req.SiteID)
	mutationMu.Lock()
	defer mutationMu.Unlock()

	if err := requireExpectedBuildCommit(
		req.ExpectedBuildCommit,
		"deleting a site",
	); err != nil {
		resp.Error = err.Error()
		return nil
	}

	if req.SiteID <= 0 {
		resp.Error = "refusing to delete a site without a positive site identity"
		return nil
	}
	if req.SubscriptionID <= 0 || req.DomainID <= 0 {
		resp.Error = "refusing to delete a site without a valid immutable hosting identity"
		return nil
	}
	canonicalDomain, err := hostname.CanonicalFQDN(req.Domain)
	if err != nil || canonicalDomain != req.Domain {
		resp.Error = "refusing to delete a site without a canonical domain"
		return nil
	}
	// The home is named after the canonical domain (D-053); a name that is
	// not canonical was refused just above and is never repaired.
	cleanHome, err := hostingpath.SiteHome(req.Domain)
	if err != nil {
		resp.Error = "refusing to delete a site without a canonical domain"
		return nil
	}
	if req.SiteHome != "" && filepath.Clean(req.SiteHome) != cleanHome {
		resp.Error = "refusing a site home that does not match the site's domain"
		return nil
	}
	expectedUsername := services.SiteUsername(canonicalDomain)
	if req.Username != expectedUsername {
		resp.Error = "refusing a system user that does not match the immutable site identity"
		return nil
	}
	if req.PHPVersion != "" {
		if err := services.ValidatePHPVersion(req.PHPVersion); err != nil {
			resp.Error = "refusing an invalid PHP version during site deletion"
			return nil
		}
	}
	if err := hostingpath.ValidateDocumentRoot(
		filepath.Join(cleanHome, "public_html"),
		req.Domain,
	); err != nil {
		resp.Error = "refusing an inconsistent immutable hosting identity"
		return nil
	}
	identityMu := siteUsernameMutex(req.Username)
	identityMu.Lock()
	defer identityMu.Unlock()

	compensation := req.CreationID != ""
	if compensation && !validCreationIdentity(req.CreationID) {
		resp.Error = "refusing to take back a creation without a valid creation identity"
		return nil
	}

	if compensation && req.CheckOnly {
		resp.Error = "refusing to check a creation's take-back: only a person's deletion is checked first"
		return nil
	}

	// D-055 (A1a): the site's file is removed by the web server it is
	// recorded on; nothing is closed or removed when that one cannot.
	ops, err := a.resolvedSiteLifecycleOpsFor(req.WebServer)
	if err != nil {
		// webServerChoiceError carries who acts and the next step (S2); the
		// site stays as it is and the deletion can be asked again.
		resp.Error = "refusing to delete a site whose recorded web server cannot remove its file here; nothing of the site was closed or removed: " + err.Error()
		return nil
	}
	var failures []siteLifecycleFailure
	keepFailure := func(step string, err error) {
		if err != nil {
			failures = append(failures, siteLifecycleFailure{step, err})
		}
	}

	// D-053 (14 December 2026): every removal of a home proves its root-only
	// mark (site_home_mark.go), before anything of the site is closed or
	// removed. A person's deletion removes the home, and what is keyed by the
	// site's name and account, only when the mark holds this domain's id, or
	// when the home is already gone (a repeated deletion, or a folder the
	// owner moved away). A creation's compensation does so only when the mark
	// holds that creation's identity: when the home is gone it never acts by
	// name, so a creation the Agent refused before making anything never
	// costs an earlier site's or the owner's folder. A home marked for another
	// site is left as it is, and the answer says so (the Panel's records go as
	// the deletion asked). What is keyed by the site's own ids goes in every
	// case.
	// Ev klasörünün işareti bu alan adını (ya da bu oluşturmayı) tutmuyorsa
	// ev, hesap ve adla bağlı her şey bırakılır; kimlikle bağlı olanlar gider.
	proof := siteHomeAbsent
	if ops.readHomeMark != nil {
		proof = proveSiteHome(ops.pathExists, ops.readHomeMark, cleanHome, req.DomainID, req.CreationID)
	}
	// Review S5 (14 December 2026): a person's deletion of a site whose
	// folder exists without any mark, or whose mark cannot be read, is not
	// half done. It stops here, before the site's tool steps are closed, its
	// web server file removed or its account touched: the site still answers
	// and the Panel keeps its row. The administrator moves the folder out of
	// the sites folder and deletes the site again; the home is then absent
	// and the rest of the site goes, the moved folder is the owner's.
	// Gözden geçirme S5: işaretsiz ya da işareti okunamayan bir klasörü olan
	// sitenin silinmesi hiçbir şey kapatılmadan ve kaldırılmadan burada durur.
	if !compensation && (proof == siteHomeNoMark || proof == siteHomeUnread) {
		reason, why := transport.SiteNotDeletedNoMark, "carries no CelikPanel mark"
		if proof == siteHomeUnread {
			reason, why = transport.SiteNotDeletedUnreadable, "has a mark that could not be read"
		}
		log.Printf("DeleteSite %s: not deleted: the folder %s %s; nothing of the site was closed or removed", req.Domain, cleanHome, why)
		resp.Success = false
		resp.NotDeleted = reason
		resp.HomeKept = &transport.SiteHomeKept{Reason: reason, Folder: cleanHome}
		resp.Error = "site not deleted: the folder " + cleanHome + " " + why + "; nothing of the site was closed or removed"
		return nil
	}
	if req.CheckOnly {
		// Nothing was closed or removed; the deletion may go on.
		resp.Success = true
		return nil
	}
	nameKeyed := proof == siteHomeOurs || (proof == siteHomeAbsent && !compensation)
	switch proof {
	case siteHomeNoMark, siteHomeOtherMark:
		// A creation's compensation of an unmarked folder, or any deletion
		// of a folder marked for another site.
		reason := transport.SiteHomeKeptNoMark
		if proof == siteHomeOtherMark {
			reason = transport.SiteHomeKeptOtherSite
		}
		resp.HomeKept = &transport.SiteHomeKept{Reason: reason, Folder: cleanHome}
		log.Printf("DeleteSite %s: the folder %s is not proved this site's (%s); it, its account and what is keyed by the name are left as they are", req.Domain, cleanHome, reason)
	case siteHomeUnread:
		// A creation's compensation only (a person's deletion stopped above).
		keepFailure("site home mark", fmt.Errorf("the mark of %s could not be read", cleanHome))
	}

	// 0. R3a fix round (L-S3, A-M6): before anything else the site is closed
	// for tool steps (an application's setup, a WordPress read or update): a
	// step that runs is killed, its unit celiktool-<id> cleared, and no new
	// one starts until the deletion ends. While a step cannot be stopped the
	// deletion does not go on: nothing was removed or read, it is reported
	// incomplete and a repeated deletion tries again.
	if ops.closeToolSteps != nil {
		reopen, err := ops.closeToolSteps(req.SiteID)
		if err != nil {
			failures = append(failures, siteLifecycleFailure{"tool step", err})
			logSiteLifecycleFailures("DeleteSite", req.Domain, failures)
			resp.Success = false
			resp.Error = "site cleanup incomplete: an application step of the site still runs; nothing was removed"
			return nil
		}
		defer reopen()
	}

	// Every step keyed by the account's name acts only on an account proved
	// to be this site's (its home is this site's immutable home), or on a
	// name no account has any more. Two domain names can derive the same
	// account name (services.SiteUsername), so the name alone proves nothing:
	// another site's account, its crontab and its FTP logins are never
	// touched (security release, 20 November 2026), the way cronTenantUser
	// already proves the account before crontab -u.
	// Hesap adiyla yapilan her adim yalniz bu sitenin oldugu kanitlanan
	// hesapta ya da artik hic olmayan bir adda calisir.
	account, username := siteAccountAbsent, req.Username
	if !nameKeyed {
		username = ""
	}
	// accountUnread: the account could not be read; it is never taken as
	// gone, so its home stays (review SF4's shape in the deletion).
	accountUnread := false
	if username != "" {
		state, err := classifySiteAccount(ops, username, cleanHome)
		switch {
		case err != nil:
			keepFailure("system user", err)
			username = ""
			accountUnread = true
		case state == siteAccountOtherSite:
			log.Printf("DeleteSite %s: the account %s belongs to another site; it, its scheduled tasks and its FTP logins are left untouched", req.Domain, username)
			username = ""
		default:
			account = state
		}
	}

	// 0b. Lab fix round (15 December 2026, F16: a new SFTP session was
	// accepted 0.66 s after a deletion began, as the account was locked only
	// after the web server, the programs, the PHP service, the limits and the
	// tasks): sign-in is closed right after the proof and the tool steps'
	// lock, before every slower step. The account is locked and expired, its
	// line leaves the file access record and its FTP logins lose their
	// passwords, so no new SSH, SFTP or FTP session can start; its sessions
	// and processes are ended later (step 4). From here until the account and
	// its access records are gone, an access change for it is refused (review
	// A-M2 b), so none makes its root and unit again in between. Sign-in that
	// cannot be closed stops the deletion here: the site still answers and
	// nothing of it was removed.
	// Giriş, kanıt ve araç adımlarının kilidinden hemen sonra, daha yavaş her
	// adımdan önce kapanır.
	if username != "" && account != siteAccountForeign {
		if ops.holdAccessGoing != nil {
			defer ops.holdAccessGoing(username)()
		}
		if ops.closeSignIn != nil {
			if err := ops.closeSignIn(username); err != nil {
				keepFailure("sign-in", err)
				logSiteLifecycleFailures("DeleteSite", req.Domain, failures)
				resp.Success = false
				resp.Error = "site cleanup incomplete: sign-in (the site's account could not be closed for new sign-ins; nothing of the site was removed)"
				return nil
			}
		}
	}

	// 1. Remove, validate and reload the vhost as one rollback-capable nginx
	// transaction. If nginx cannot confirm the site is no longer served, do not
	// destroy any tenant resource behind that still-live route.
	// The vhost's file is named after the domain: a home that is not proved
	// this site's may be a later site's of the same name, whose vhost it is.
	if !nameKeyed {
		log.Printf("DeleteSite %s: the vhost of the name is left: the site's home is not proved this site's", req.Domain)
	} else if err := ops.removeVhost(req.Domain); err != nil {
		failures = append(failures, siteLifecycleFailure{"nginx vhost", err})
		logSiteLifecycleFailures("DeleteSite", req.Domain, failures)
		resp.Success = false
		resp.Error = "site cleanup incomplete: nginx vhost"
		return nil
	}

	// 2. Supervised app unit (node projects) — harmless when absent.
	keepFailure("application unit", ops.removeAppUnit(req.SiteID))

	// 2a. R3a: the site's own PHP service (site_php_service.go): stopped,
	// disabled and removed before its limits, its account and its home go.
	// A site of the shared form has none, and nothing is called for it.
	// While it is not removed the deletion stops here, reported incomplete:
	// the account, its home and its limits are never removed under a running
	// service, and a repeated deletion finds the service again.
	// 2a. Sitenin kendi PHP hizmeti, sınırlarından, hesabından ve evinden önce
	// durdurulur ve kaldırılır; kaldırılamazsa silme burada durur.
	if ops.removePerSitePHP != nil {
		aside, err := ops.removePerSitePHP(req.SiteID, req.Username, cleanHome)
		resp.SliceFilesAside = append(resp.SliceFilesAside, aside...)
		if err != nil {
			failures = append(failures, siteLifecycleFailure{"PHP service", err})
			logSiteLifecycleFailures("DeleteSite", req.Domain, failures)
			resp.Success = false
			resp.Error = "site cleanup incomplete: PHP service (the site's account, files and limits are kept until it is removed)"
			return nil
		}
	}

	// 2b. S4 R2a: the site's slice goes with it (a later site with the same
	// id never inherits it); an owner's edit is moved aside, not lost.
	if ops.removeSiteSlice != nil {
		aside, err := ops.removeSiteSlice(req.SiteID)
		keepFailure("site limits file", err)
		resp.SliceFilesAside = append(resp.SliceFilesAside, aside...)
	}
	// 2c. S4 R2b: the site's timers and task files.
	if ops.removeSiteTasks != nil {
		aside, err := ops.removeSiteTasks(req.SiteID)
		keepFailure("scheduled tasks", err)
		resp.SliceFilesAside = append(resp.SliceFilesAside, aside...)
	}

	// 3. PHP-FPM pool for this site.
	if req.PHPVersion != "" {
		keepFailure("PHP-FPM pool", ops.deletePool(req.SiteID, req.PHPVersion))
	}

	// 3b. The account's scheduled tasks (alpha.134): `userdel` leaves the
	// crontab behind. Removed before the account, and again by file when an
	// earlier attempt already removed the account.
	// 3b. Hesabın zamanlanmış görevleri: userdel crontab'ı bırakır.
	if username != "" && account != siteAccountForeign && ops.removeCrontab != nil {
		keepFailure("scheduled tasks", ops.removeCrontab(username))
	}

	// 4. System user — never a system account, even if asked.
	// 4. Sistem kullanıcısı — istense bile asla bir sistem hesabı değil.
	// accountGone: the account's removal succeeded, or there was none; the
	// home is removed only then (review S6), so a home is never taken from
	// an account that stays.
	accountGone := !accountUnread
	if username != "" && account == siteAccountForeign {
		// A system account, or one whose home is outside the hosting tree:
		// refused and named, as before (removeSiteUser says why).
		if err := removeSiteUser(ops, username, cleanHome); err != nil {
			keepFailure("system user", err)
			accountGone = false
		}
	} else if username != "" {
		// 4. Review S6 (14 December 2026), in this order: (1) sign-in was
		// closed at step 0b; (2) every process of the account's uid (its
		// sessions, its FTP logins' sessions, anything else) is ended and
		// proved gone (site_account_close.go); (3) only then the detach, the
		// root, the account and the home. While a process cannot be ended
		// nothing of the account is removed; the deletion is reported
		// incomplete, typed, and a second deletion goes on from there.
		// Giriş 0b'de kapandı; önce hesabın her süreci kanıtlı biçimde biter;
		// ayırma ve kaldırma ancak hiçbir süreç kalmadığında yapılır.
		if account == siteAccountThisSite {
			if err := ops.killUser(username); err != nil {
				keepFailure("site processes", err)
				logSiteLifecycleFailures("DeleteSite", req.Domain, failures)
				resp.Success = false
				// The web server file went at step 1 (this home is the site's
				// or already gone), so the site no longer answers; sign-in is
				// closed; the account, its files and its access folder stay.
				resp.Incomplete = transport.SiteDeleteIncompleteProcesses
				resp.Error = "site cleanup incomplete: site processes (a process of the account " + username +
					" could not be ended; sign-in is closed and the site no longer answers; the account, its files and its access folder are kept)"
				return nil
			}
		}
		// 4a. Additional FTP logins first: an account left with the site's
		// uid would outlive the site. If they cannot be removed, the site's
		// account and its home stay too (its uid is not freed) and the
		// deletion is reported incomplete, so it can be repeated.
		if ops.forgetLogins != nil {
			if err := ops.forgetLogins(username); err != nil {
				keepFailure("FTP logins", err)
				logSiteLifecycleFailures("DeleteSite", req.Domain, failures)
				resp.Success = false
				resp.Error = "site cleanup incomplete: FTP logins (the site's account and its files are kept until they are removed)"
				return nil
			}
		}
		// 4a'. The account's own file access root (13 December 2026): taken
		// away before the account, like the logins; if it cannot be, the
		// account and its home stay and the deletion is reported incomplete.
		if ops.forgetView != nil {
			var kept *fileAccessUnitKeptError
			if err := ops.forgetView(username); errors.As(err, &kept) {
				// Review B-M1: the owner's unit file is kept; the site's folder
				// was detached and the root removed all the same.
				resp.AccessUnitKept = kept.Path
			} else if err != nil {
				keepFailure("file access folder", err)
				logSiteLifecycleFailures("DeleteSite", req.Domain, failures)
				resp.Success = false
				resp.Error = "site cleanup incomplete: file access folder (the site's account and its files are kept until it is removed)"
				return nil
			}
		}
		// 4b'. Review SF2 (14 December 2026): nothing of the account runs any
		// more; its home's top folder becomes root's and closed (0700) before
		// the account goes, so a home that stays for any reason is never
		// reachable by a later account that gets the same uid. While it
		// cannot be closed, the account and its files are kept and the
		// deletion is reported incomplete; a second deletion goes on from
		// here (the home's mark is root's and is still read).
		// Hesap silinmeden önce sitenin klasörü root'a verilir ve kapatılır.
		if ops.closeHome != nil {
			if err := ops.closeHome(cleanHome); err != nil {
				keepFailure("site folder", err)
				logSiteLifecycleFailures("DeleteSite", req.Domain, failures)
				resp.Success = false
				resp.Error = "site cleanup incomplete: site folder (the site's folder could not be closed to its account; the account and its files are kept)"
				return nil
			}
		}
		if err := removeSiteUser(ops, username, cleanHome); err != nil {
			// userdel -r refuses a home it does not own (shadow 4.17 on
			// Debian 13 exits 12 after it removed the account) and fails the
			// same way on a home it cannot remove: the account is read again,
			// and an account that is gone is gone; its home goes below.
			if siteAccountGoneNow(ops, username) {
				log.Printf("DeleteSite %s: removing the account %s reported %v, but the account is gone; its home is removed by the walk", req.Domain, username, err)
			} else {
				keepFailure("system user", err)
				accountGone = false
			}
		}
		if ops.forgetAccess != nil {
			ops.forgetAccess(username)
		}
	}
	// 4b. S4 R2b second fix round: the deleted account's service manager
	// mask goes with it (its uid may later be any account's).
	if ops.syncUserManagers != nil {
		if err := ops.syncUserManagers(); err != nil {
			log.Printf("DeleteSite %s: %v", req.Domain, err)
		}
	}
	// 17 Dec 2026: the deleted account's session limits go with it.
	if ops.syncSessionLimits != nil {
		ops.syncSessionLimits(nil)
	}
	// R4a: the deleted account and its ports leave the reach table (a port
	// a process of it still listens on stays until the next step).
	if ops.reachAccount != nil {
		if err := ops.reachAccount(username, true); err != nil {
			log.Printf("DeleteSite %s: the reach table: %v", req.Domain, err)
		}
	}

	// 5. Files — only a home proved this site's (above). The home was made
	// root's before the account went, so userdel -r leaves it (or, where it
	// removes it, nothing is left here); the walk removes the account's links
	// in it as links, never followed.
	// 5. Dosyalar — klasör hesap silinmeden root'a verildi; yürüyüş kaldırır.
	// Review S6: never while the account stays (its removal failed above):
	// the next deletion removes the account first, then the home.
	if nameKeyed && accountGone {
		// Review SF2: by the descriptor walk beneath the sites folder (never
		// into a mount, never a link followed); a home that cannot be removed
		// stays root's and closed.
		removeHome := ops.removeAll
		if ops.removeHome != nil {
			removeHome = ops.removeHome
		}
		keepFailure("site files", removeHome(cleanHome))
	}

	// 5b. The site's own kept staging folders in the sites root (review
	// A-M6), by descriptor: the sites root holds site folders only.
	if ops.removeStaging != nil {
		keepFailure("staging folders", ops.removeStaging(req.DomainID))
	}

	// 6. The site's logs and its certificate challenge folder (alpha.134):
	// nothing writes them once the vhost is gone.
	// 6. Sitenin günlükleri ve sertifika doğrulama klasörü.
	if ops.removeSiteLogs != nil && nameKeyed {
		keepFailure("site logs", ops.removeSiteLogs(req.Domain, req.DomainID))
	}
	if ops.removeChallengeRoot != nil {
		keepFailure("certificate challenge folder", ops.removeChallengeRoot(req.SubscriptionID, req.DomainID))
	}
	// 7. What stays on purpose is measured, so the answer names it.
	if ops.measureBackups != nil {
		resp.KeptBackups = ops.measureBackups(req.SubscriptionID, req.DomainID)
	}

	if len(failures) > 0 {
		logSiteLifecycleFailures("DeleteSite", req.Domain, failures)
		steps := make([]string, 0, len(failures))
		for _, failure := range failures {
			steps = append(steps, failure.step)
		}
		resp.Success = false
		resp.Error = "site cleanup incomplete: " + strings.Join(steps, ", ")
		return nil
	}

	resp.Success = true
	return nil
}
