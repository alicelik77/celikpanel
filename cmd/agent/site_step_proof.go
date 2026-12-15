package main

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The proof of a site before a step acts on it (14 December 2026, D-053,
// last fix round; docs/TENANT-ISOLATION.md 3b). A site's folder is named
// after its domain, and a domain's name can be given to a later site of
// another customer once the first one is deleted. The Panel reads the
// domain's row by its id right before it sends a step; the Agent holds the
// same rule by itself: every RPC that reads or writes inside a site's home,
// its logs or its staging, or changes the site's account, its services or
// its scheduled tasks, and is given the domain's name, proves first that the
// home carries the root-only mark of the request's domain id
// (site_home_mark.go). A home that is absent, unmarked, unreadable or marked
// for another id is refused with a typed answer (transport.SiteNotProved)
// before anything is staged, read or written. A domain id of 0 or less is
// refused too; it never means "no proof wanted". site_step_proof_linux_test.go
// names every RPC that proves (siteStepRPCs) and every RPC given a site's
// name or path that does not, with its reason (siteStepExceptions), and
// holds both against the Agent's methods, so a new RPC of the family cannot
// be added without one or the other.
//
// While a step runs, its proof holds the domain id's lock shared; a
// deletion of the site holds it alone (DeleteSite), so a step and a deletion
// of the same site exclude each other: a step that proved the mark never
// acts after the deletion removed the home, and a deletion never removes a
// home a proved step is still writing in. A deletion that finds a step
// running does not wait for it beyond a few seconds: it answers, typed, that
// a step of the site still runs and that nothing was changed
// (transport.SiteNotDeletedStepRunning). The site's own mutex is keyed by
// the site's id, which is another number than the domain's id
// (internal/db/migrations/001_full_schema.sql: sites.id and domains.id are
// two tables' keys), so it cannot serve. The proof is the first thing an RPC
// does, before any other lock it takes, and no RPC that proves calls another
// that proves, so the shared lock is never taken twice by one step.
//
// Bir sitenin klasörü alan adıyla adlandırılır; ad silinen bir siteden sonra
// başka bir müşterinin yeni sitesine verilebilir. Site adıyla gelen ve sitenin
// evinde, günlüklerinde, hesabında, hizmetlerinde ya da zamanlanmış
// görevlerinde iş yapan her RPC önce evin işaretinin isteğin alan kimliğini
// tuttuğunu kanıtlar; kanıtlanamayan ev hiçbir şey okunmadan ve yazılmadan
// reddedilir. Kimliği 0 ya da daha küçük olan istek de reddedilir.

// siteNotProvedReason is the reason word of an answer that carries a reason
// field of its own (a runtime or service app step, a restore's code).
const siteNotProvedReason = "site_not_proved"

// siteStepRefusal is the typed answer of a step that was not proved.
type siteStepRefusal struct {
	Domain string
	Reason string
}

func (e *siteStepRefusal) Error() string {
	return fmt.Sprintf("%s(%s): the folder named after %q is not proved to be the site of this request; nothing was read or written",
		transport.SiteNotProved, e.Reason, e.Domain)
}

// isSiteStepRefusal says whether err is a step's typed refusal.
func isSiteStepRefusal(err error) bool {
	var refusal *siteStepRefusal
	return errors.As(err, &refusal)
}

// siteStepLocks: one shared lock per domain id. A proved step holds it
// shared until it returns; a deletion holds it alone.
var siteStepLocks struct {
	locks sync.Map
}

func siteStepLock(domainID int) *sync.RWMutex {
	if m, ok := siteStepLocks.locks.Load(domainID); ok {
		return m.(*sync.RWMutex)
	}
	m, _ := siteStepLocks.locks.LoadOrStore(domainID, &sync.RWMutex{})
	return m.(*sync.RWMutex)
}

// siteDeletionLockWait bounds how long a deletion tries to take the domain
// id's lock while a step of the site runs; siteDeletionLockPoll is the pause
// between two tries. Variables only so that a test can shorten them.
var (
	siteDeletionLockWait = 3 * time.Second
	siteDeletionLockPoll = 50 * time.Millisecond
)

// lockSiteForDeletion holds the domain id's lock alone: no proved step of
// the site runs until the returned function is called. Review SF6 (14
// December 2026): it never waits behind a running step. It tries with
// TryLock for at most wait (a check tries once, wait 0), so no waiting
// writer is ever registered and later steps of the site never queue behind
// a deletion; a deletion never runs after nobody waits for its answer.
// ok=false: a step of the site still runs and nothing was taken.
func lockSiteForDeletion(domainID int, wait time.Duration) (unlock func(), ok bool) {
	lock := siteStepLock(domainID)
	deadline := time.Now().Add(wait)
	for {
		if lock.TryLock() {
			return lock.Unlock, true
		}
		if !time.Now().Before(deadline) {
			return func() {}, false
		}
		time.Sleep(siteDeletionLockPoll)
	}
}

// siteStepExists and siteStepReadMark read the home (seams of the tests).
var (
	siteStepExists = func(path string) (bool, error) {
		_, err := os.Lstat(path)
		if err == nil {
			return true, nil
		}
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	siteStepReadMark = readSiteHomeMark
)

// proveSiteStepHome is the proof itself: the domain id, the name and the
// home's mark.
func proveSiteStepHome(domain string, domainID int) error {
	if domainID <= 0 {
		return &siteStepRefusal{Domain: domain, Reason: transport.SiteNotProvedNoIdentity}
	}
	home, err := hostingpath.SiteHome(domain)
	if err != nil {
		return &siteStepRefusal{Domain: domain, Reason: transport.SiteNotProvedName}
	}
	switch proveSiteHome(siteStepExists, siteStepReadMark, home, domainID, "") {
	case siteHomeOurs:
		return nil
	case siteHomeAbsent:
		return &siteStepRefusal{Domain: domain, Reason: transport.SiteNotProvedAbsent}
	case siteHomeNoMark:
		return &siteStepRefusal{Domain: domain, Reason: transport.SiteNotProvedNoMark}
	case siteHomeOtherMark:
		// Review minor 7: a mark of a later site of this name means the
		// request is out of date and that folder is a live site; the
		// administrator must not be told to move it aside.
		if mark, err := siteStepReadMark(home); err == nil && mark.DomainID > domainID {
			return &siteStepRefusal{Domain: domain, Reason: transport.SiteNotProvedLaterSite}
		}
		return &siteStepRefusal{Domain: domain, Reason: transport.SiteNotProvedOtherSite}
	default:
		return &siteStepRefusal{Domain: domain, Reason: transport.SiteNotProvedUnreadable}
	}
}

// siteStepProofOff is set by cmd/agent's TestMain only, for the tests of
// other things, whose sites live in temporary folders without a mark;
// site_step_proof_linux_test.go turns the proof back on and runs it against every
// RPC of siteStepRPCs. Nothing outside the tests sets it.
var siteStepProofOff bool

// proveSiteStep proves the site and holds its domain id's lock shared. The
// returned function releases it; on a refusal it is a no-op and nothing is
// held.
func proveSiteStep(domain string, domainID int) (func(), error) {
	if domainID <= 0 {
		// No lock to hold for an id that names no site; it is refused
		// before anything else.
		if siteStepProofOff {
			return func() {}, nil
		}
		return func() {}, proveSiteStepHome(domain, domainID)
	}
	lock := siteStepLock(domainID)
	lock.RLock()
	if !siteStepProofOff {
		if err := proveSiteStepHome(domain, domainID); err != nil {
			lock.RUnlock()
			return func() {}, err
		}
	}
	var once sync.Once
	return func() { once.Do(lock.RUnlock) }, nil
}

// proveSiteStepDir proves the site of a step that names a folder of the
// site (an application's folder, a document root): the folder must lie in
// the home of the site the request names (domain, when the request carries
// one), and that home must be proved for the domain id.
func proveSiteStepDir(domain string, domainID int, dir string) (func(), error) {
	if siteStepProofOff {
		return proveSiteStep(domain, domainID)
	}
	name, ok := hostingpath.WithinSiteHome(dir)
	if !ok || (domain != "" && name != domain) {
		if domain == "" {
			domain = name
		}
		return func() {}, &siteStepRefusal{Domain: domain, Reason: transport.SiteNotProvedName}
	}
	return proveSiteStep(name, domainID)
}

// siteStepSite is one site a step names: its domain and domain id.
type siteStepSite struct {
	Domain   string
	DomainID int
}

// proveSiteSteps proves several sites of one step (a copy's source and
// target) in the order of their domain ids, so two steps never wait on each
// other's locks.
func proveSiteSteps(sites ...siteStepSite) (func(), error) {
	ordered := append([]siteStepSite(nil), sites...)
	for i := 1; i < len(ordered); i++ {
		for j := i; j > 0 && ordered[j].DomainID < ordered[j-1].DomainID; j-- {
			ordered[j], ordered[j-1] = ordered[j-1], ordered[j]
		}
	}
	var releases []func()
	release := func() {
		for i := len(releases) - 1; i >= 0; i-- {
			releases[i]()
		}
	}
	seen := map[int]bool{}
	for _, site := range ordered {
		if site.DomainID > 0 && seen[site.DomainID] {
			continue
		}
		seen[site.DomainID] = true
		done, err := proveSiteStep(site.Domain, site.DomainID)
		if err != nil {
			release()
			return func() {}, err
		}
		releases = append(releases, done)
	}
	return release, nil
}
