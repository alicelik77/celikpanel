package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Every change of a site whose PHP runs in a service of its own (R3a part 4,
// 2 Dec 2026). The Panel's pool writes for such a site (the pool page's save,
// the site's own PHP settings, the plan's and the disk's re-render, the
// configuration page's take and recreate, the PHP version choice) reach this
// instead of the shared form's pool:
//
//   - a write of the configuration (services.ApplyPerSitePHPConfig): the same
//     values as the shared form's pool, D-031 (an owner's change kept),
//     checked by the version's own FPM program run as the site's account,
//     taken by a graceful reload of that site's service alone while it runs;
//   - the version switch (switchPerSitePHPService): the new version's program
//     checks the configuration before anything else is changed; then the unit
//     names the new program, the service restarts once (graceful) and is
//     proven to answer; any failure puts the previous version's files back
//     and starts it again. A unit runs one program at a time under the fixed
//     name, so the old and the new cannot answer side by side: the stop of
//     the old comes right before the start of the new, after every check
//     that can be made before it;
//   - the same version chosen again: the service is written again where a
//     part of it is missing (writePerSitePHPService: only absent files are
//     written), started and proven: the way on when its unit file is gone.
//
// Nothing here reloads, restarts or stops the shared PHP-FPM service or
// another site's service. A site whose service's two files are both gone is
// refused with the "gone" reason for every change but the version choice,
// which sets the service up again at the chosen version; on a host that
// cannot hold such a service at all that choice is refused "gone" too, and
// the Panel then gives the site the shared form's pool (R3-0's way out).
//
// Sitenin kendi PHP hizmetine her değişiklik yalnız o hizmeti yeniden yükler
// ya da yeniden başlatır; ortak PHP-FPM hizmetine ve başka sitelere dokunmaz.

// perSitePHPAccountOf is the site's account (the one source of User=), proved
// as a site's creation proves it (R3a fix round, A-S2): the site home is
// derived from the request's canonical domain name, never from the
// account, and the account named by the request must live exactly there
// (serviceAppLookupAccountByName). Two domain names can derive the same
// account name; a request without that identity (an earlier Panel), or whose
// account lives in another site's home, is refused: nothing is written and
// the name alone is never taken.
func perSitePHPAccountOf(req transport.SitePoolRequest) (serviceAppAccount, *transport.SiteFileResult) {
	refuse := func(detail string) (serviceAppAccount, *transport.SiteFileResult) {
		refused := perSitePHPIdentityRefused(req.SiteID, detail)
		return serviceAppAccount{}, &refused
	}
	if req.SubscriptionID < 1 || req.DomainID < 1 {
		return refuse("the change did not name the site's subscription and domain, so the account " + req.Username + " could not be proved to be this site's; nothing was changed")
	}
	home, err := hostingpath.SiteHome(req.Domain)
	if err != nil {
		return refuse("the change did not name the site's domain in its canonical form, so the account " + req.Username +
			" could not be proved to be this site's; nothing was changed")
	}
	account, err := serviceAppLookupAccountByName(req.Username, home)
	if err != nil {
		return refuse(err.Error() + " (its home must be " + home + "); nothing was changed")
	}
	return account, nil
}

// perSitePHPIdentityRefused is the answer of a change whose site could not be
// proved to be the account's: nothing was written.
func perSitePHPIdentityRefused(siteID int, detail string) transport.SiteFileResult {
	return transport.SiteFileResult{
		Kind: transport.SiteFileKindPHPPool, Path: services.PerSitePHPConfigPath(siteID),
		State: transport.SiteFileStateUnknown, Outcome: transport.SiteFileOutcomeRefused,
		Reason: transport.SiteFileReasonPerSitePHPIdentity, Detail: boundedDetail(detail, nil),
	}
}

// perSitePHPUnitIdentityMismatch ties the request's site number to the proved
// account (R3a second fix round, M-2): perSitePHPAccountOf proves the account
// from the subscription and the domain, never that SiteID is theirs. When the
// site number's unit file is on the server, its User= and the site home it
// binds (BindPaths=<the unit's bind source>:<home>) must be exactly the
// account's name and home; anything else (another account, another home, no
// such line or more than one, a file that is a link or cannot be read) is the
// reason the change is refused. "" when they match. It reads only the unit
// file CelikPanel writes (an owner's drop-in is not read: it cannot change
// which site a unit file was written for).
func perSitePHPUnitIdentityMismatch(siteID int, account serviceAppAccount) string {
	path := perSitePHPUnitFile(siteID)
	users, homes, why := perSitePHPUnitUsersAndHomes(siteID)
	if why != "" {
		return why + "; nothing was changed"
	}
	if len(users) != 1 || users[0] != account.Name {
		return fmt.Sprintf("the unit file %s runs as %s, not as the site's account %s, so the change does not belong to site %d; nothing was changed", path, strings.Join(users, ", "), account.Name, siteID)
	}
	if len(homes) != 1 || homes[0] != account.Home {
		return fmt.Sprintf("the unit file %s binds %s, not the site's home %s, so the change does not belong to site %d; nothing was changed", path, strings.Join(homes, ", "), account.Home, siteID)
	}
	return ""
}

// perSitePHPUnitUsersAndHomes reads the site number's unit file CelikPanel
// writes (never through a link, bounded): its User= values and the site homes
// it binds (BindPaths=<the unit's bind source>:<home>). why says why it could
// not be read ("" when it was).
func perSitePHPUnitUsersAndHomes(siteID int) (users, homes []string, why string) {
	unit := services.PerSitePHPUnit(siteID)
	path := perSitePHPUnitFile(siteID)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, nil, "the unit file " + path + " is not a regular file, so it could not be proved to be this site's"
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, "the unit file " + path + " could not be read (" + err.Error() + ")"
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, perSitePHPUnitReadCap))
	if err != nil {
		return nil, nil, "the unit file " + path + " could not be read (" + err.Error() + ")"
	}
	source := sitesandbox.BindSource(unit) + ":"
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "User":
			users = append(users, strings.TrimSpace(value))
		case "BindPaths":
			for _, field := range strings.Fields(value) {
				if bound, found := strings.CutPrefix(field, source); found {
					bound = strings.TrimSuffix(strings.TrimSuffix(bound, ":rbind"), ":norbind")
					homes = append(homes, bound)
				}
			}
		}
	}
	return users, homes, ""
}

// perSitePHPGone is the refusal of a change of a site whose own PHP service
// is not (all) on the server: nothing is written; the Panel words the way on.
func perSitePHPGone(siteID int, detail string) transport.SiteFileResult {
	result := transport.SiteFileResult{
		Kind: transport.SiteFileKindPHPPool, Path: services.PerSitePHPConfigPath(siteID),
		State: transport.SiteFileStateUnknown, Outcome: transport.SiteFileOutcomeRefused,
		Reason: transport.SiteFileReasonPerSitePHPGone, Detail: detail,
	}
	return result
}

// reloadPerSitePHPService reloads one site's service while it runs (USR2:
// the master re-reads its configuration and replaces its workers after their
// request). A stopped service (suspended by the security emergency, stopped
// by the owner) is left stopped: it reads the file when it next starts.
func reloadPerSitePHPService(siteID int) error {
	unit := services.PerSitePHPUnit(siteID)
	if nodeSiteActive(unit) != "active" {
		return nil
	}
	if out, err := appUnitSystemctl(systemctlArgs("reload", unit)...); err != nil {
		return fmt.Errorf("systemctl reload %s: %v: %s (journalctl -u %s says why)", unit, err, strings.TrimSpace(string(out)), strings.TrimSuffix(unit, ".service"))
	}
	return nil
}

// applyPerSitePHPPool is the Agent's ApplySitePool for a site whose record
// names its own PHP service.
func applyPerSitePHPPool(req transport.SitePoolRequest) (transport.SiteFileResult, error) {
	if req.SiteID < 1 {
		return transport.SiteFileResult{}, errors.New("a positive site identity is required")
	}
	// R3a fix round (A-S2): the account is proved to be this site's before
	// anything else is read or written.
	account, refused := perSitePHPAccountOf(req)
	if refused != nil {
		log.Printf("site %d: a change of its own PHP service was refused: %s", req.SiteID, refused.Detail)
		return *refused, nil
	}
	files := perSitePHPServiceFiles(req.SiteID)
	// R3a second fix round (M-2): the site number is tied to the proved
	// account by its unit file when that is on the server. Without it (a new
	// site, or a unit file that is gone) nothing on the server names the
	// site's account: the Panel's record of the site (its number, subscription
	// and domain, sent together) and the home derived from the last two stand.
	if files.UnitFile {
		if why := perSitePHPUnitIdentityMismatch(req.SiteID, account); why != "" {
			log.Printf("site %d: a change of its own PHP service was refused: %s", req.SiteID, why)
			return perSitePHPIdentityRefused(req.SiteID, why), nil
		}
	}
	if files.Gone() && req.Operation != transport.SitePoolOperationSwitch {
		return perSitePHPGone(req.SiteID, "the site's own PHP service "+files.Unit+" is no longer on the server; choosing the site's PHP version again sets it up again"), nil
	}
	if req.Operation == transport.SitePoolOperationSwitch {
		return switchPerSitePHPService(req, account, files)
	}
	if !files.UnitFile {
		return perSitePHPGone(req.SiteID, "the unit file of "+files.Unit+" is no longer on the server; choosing the site's PHP version again writes it"), nil
	}
	unit := services.PerSitePHPUnit(req.SiteID)
	config := services.PerSitePHPConfigPath(req.SiteID)
	var checkRefused *perSitePHPError
	result, err := services.ApplyPerSitePHPConfig(req, services.PerSitePHPServiceChange{
		Home: account.Home, GroupID: account.GID,
		Validate: func() error {
			err := perSitePHPConfigTest(account, services.PerSitePHPProgramPath(req.PHPVersion), config)
			if r := perSitePHPStepRefusal(err); r != nil {
				checkRefused = r
			}
			return err
		},
		Reload: func() error { return reloadPerSitePHPService(req.SiteID) },
		Active: func() string { return nodeSiteActive(unit) },
	})
	return perSitePHPStepRefusedResult(result, err, checkRefused)
}

// perSitePHPStepRefusedResult (R4c6, N3) answers a configuration whose check
// as the site's account was refused before it ran: not the configuration's
// fault, the administrator's prerequisite, with the step's whole line. Any
// other result is returned as it is.
func perSitePHPStepRefusedResult(result transport.SiteFileResult, err error, refused *perSitePHPError) (transport.SiteFileResult, error) {
	if refused == nil || err != nil || result.Outcome != transport.SiteFileOutcomeFailed {
		return result, err
	}
	result.Reason, result.Detail = transport.SiteFileReasonStepRefused, refused.Detail
	return result, nil
}

// switchPerSitePHPService moves a site's own PHP service to another PHP
// version, or writes it again at its own version (the same version chosen
// again). Its answer is the configuration's result, as a pool switch's.
func switchPerSitePHPService(req transport.SitePoolRequest, account serviceAppAccount, files transport.SitePHPServiceFiles) (transport.SiteFileResult, error) {
	from, to := req.PHPVersion, req.NewPHPVersion
	if err := services.ValidatePHPVersion(to); err != nil {
		return transport.SiteFileResult{}, err
	}
	// R3a fifth fix round (minor 3) and sixth fix round (SF-1): every way
	// this entry can enable or start the site's own PHP service (the move to
	// another version, Apply beside the site's own version, the service set
	// up again where its files are gone) holds the security emergency lock's
	// mutex for its whole duration, taken BEFORE the managed configurations'
	// lock (the lock handler takes only its own mutex and never calls into a
	// switch or Apply, so the order is the same everywhere): a lock of the
	// version left waits and then finds the unit as this left it; a lock that
	// finished just before is seen here, from systemd, before anything is
	// written, and the version it holds is refused, nothing changed.
	defer lockEmergencyForSitePHP()()
	// R3a sixth fix round (SF-3): the deadline starts once the mutex is held,
	// so a switch that waited behind a lock still has all of it for its
	// restart, its proof and a put-back's proof.
	ctx, cancel := perSitePHPDeadline()
	defer cancel()
	if refused, ok := perSitePHPSwitchToLockedVersion(req.SiteID, from, to); !ok {
		return refused, nil
	}
	write := perSitePHPRequest{SiteID: req.SiteID, Username: account.Name, Version: to, Home: account.Home, Limits: req.PHPLimits, Slice: req.Slice}
	if from == to || files.Gone() {
		// Written again where a part of it is missing (all of it when both
		// files are gone, at the chosen version), started and proven. R3a
		// fix round (L-S2): a file the owner changed is kept and the service
		// is started from it; the answer says so (and, when the sandbox proof
		// could not confirm the site's limits on it, that too: the service is
		// then not stopped).
		write.KeepOwnerFiles = true
		outcome, err := perSitePHPRewrite(ctx, write)
		result := perSitePHPConfigResult(req.SiteID)
		// R3a fifth fix round (SF-a): the owner's links that could not be put
		// back after the enable are named first in the answer's detail.
		withOwnerLinks := func(result transport.SiteFileResult) (transport.SiteFileResult, error) {
			if outcome.OwnerLinks != "" {
				result.Detail = boundedDetail(joinNotes(outcome.OwnerLinks, result.Detail), nil)
			}
			return result, nil
		}
		if err == nil && outcome.LimitsUnconfirmed != "" {
			result.Outcome, result.Reason = transport.SiteFileOutcomeUnchanged, transport.SiteFileReasonPerSitePHPLimitsUnconfirmed
			if outcome.DropIn != "" {
				// R3a third fix round (S4): the owner's drop-in folder is
				// among the kept files the detail names.
				result.Reason = transport.SiteFileReasonPerSitePHPDropIn
			}
			// R3a fifth fix round (SF-b): what failed comes first, so the
			// bound never cuts it, and on its own for the Panel's words; the
			// kept files are present and may be the cause.
			result.LimitsWhy = outcome.LimitsUnconfirmed
			result.Detail = boundedDetail(perSitePHPLimitsDetail(outcome.LimitsUnconfirmed, outcome.Kept), nil)
			return withOwnerLinks(result)
		}
		if err == nil && len(outcome.Kept) > 0 {
			result.Outcome, result.Reason = transport.SiteFileOutcomeUnchanged, transport.SiteFileReasonPerSitePHPKept
			result.Detail = boundedDetail("kept "+strings.Join(outcome.Kept, ", "), nil)
			return withOwnerLinks(result)
		}
		if err != nil {
			if files.Gone() && perSitePHPErrorCode(err) == PerSitePHPHostCannot {
				// This host cannot hold a site's own service at all: the
				// Panel gives the site the shared form's pool (R3-0's way).
				return perSitePHPGone(req.SiteID, "this server cannot hold the site's own PHP service: "+err.Error()), nil
			}
			result.Outcome, result.Reason, result.Detail = transport.SiteFileOutcomeFailed, perSitePHPErrorCode(err), boundedDetail(err.Error(), nil)
			if failed := (*perSitePHPError)(nil); errors.As(err, &failed) && failed.Code == PerSitePHPStepRefused {
				// R4c6 (N3): the refused step's whole line, never cut.
				result.Reason, result.Detail = transport.SiteFileReasonStepRefused, failed.Detail
			}
			return result, nil
		}
		result.Outcome = transport.SiteFileOutcomeWritten
		if outcome.Restarted != "" {
			// R3a third fix round (S3, SF-2): it ran, but the web server could
			// not reach it; it was restarted once and answers now.
			result.Reason = transport.SiteFileReasonPerSitePHPRestarted
			result.Detail = boundedDetail("restarted: "+outcome.Restarted, nil)
		}
		return withOwnerLinks(result)
	}
	if !files.UnitFile || !files.ConfigFile {
		return perSitePHPGone(req.SiteID, "a part of "+files.Unit+" is missing; choose PHP "+from+" again first, which writes it again"), nil
	}
	if code, why := perSitePHPHostRefusal(ctx, to); code != "" {
		result := perSitePHPConfigResult(req.SiteID)
		result.Outcome, result.Reason, result.Detail = transport.SiteFileOutcomeRefused, code, why
		return result, nil
	}
	caps := perSitePHPCaps(ctx)
	unit := services.PerSitePHPUnit(req.SiteID)
	wasActive := nodeSiteActive(unit) == "active"
	unlock := services.LockManagedConfigs()
	defer unlock()

	// R3a fix round (L-M3, documented, not built in this round): an Agent or
	// Panel cut short inside a switch can leave the version the screen shows
	// (the record) different from the one that runs, in three windows:
	//   a. after step 2 wrote the unit for `to` and daemon-reload, before the
	//      restart: the running master is still `from`'s program; any later
	//      start (a reboot, a crash) starts `to`'s while the record says
	//      `from`;
	//   b. after the restart on `to`, before the Panel's record takes `to`:
	//      `to` runs, the record says `from`;
	//   c. a put-back that did not complete (Restore unconfirmed): the
	//      answer says so and the log names the state left.
	// The way back today: choose the version the screen shows again (it
	// writes the unit for that version and starts the service where it did
	// not run); a running master on another program takes the unit's program
	// at its next restart (the administrator: systemctl restart
	// celikphp-<id>). The state read does not yet compare the unit's program
	// with the record and with the running master's.

	// 1. The configuration at the new version, checked by the new version's
	// program as the site's account; nothing is reloaded yet (the running
	// service keeps its own copy in memory). A configuration the switch
	// leaves unchanged is checked by the new program all the same.
	var checkRefused *perSitePHPError
	checkNew := func() error {
		err := perSitePHPConfigTest(account, services.PerSitePHPProgramPath(to), services.PerSitePHPConfigPath(req.SiteID))
		if r := perSitePHPStepRefusal(err); r != nil {
			checkRefused = r
		}
		return err
	}
	configResult, err := services.ApplyManagedSiteFile(
		services.PerSitePHPConfigFileForSwitch(req, to, account.Home, account.GID), checkNew, nil)
	if err != nil || !services.SiteFileApplied(configResult.Outcome) {
		return perSitePHPStepRefusedResult(configResult, err, checkRefused)
	}
	if configResult.Outcome == transport.SiteFileOutcomeUnchanged {
		if err := checkNew(); err != nil {
			configResult.Outcome, configResult.Reason = transport.SiteFileOutcomeFailed, transport.SiteFileReasonConfigRefused
			configResult.Restore = transport.SiteFileRestoreConfirmed
			configResult.Detail = boundedDetail("PHP "+to+" refuses the site's configuration: "+err.Error(), nil)
			return perSitePHPStepRefusedResult(configResult, nil, checkRefused)
		}
	}
	// 2. The unit naming the new program (D-031: an owner's change kept).
	unitText, err := services.RenderPerSitePHPUnit(perSitePHPServiceFor(write, account, caps))
	if err == nil {
		var unitResult transport.SiteFileResult
		unitResult, err = applyPerSitePHPUnitFile(req.SiteID, unitText, transport.SiteFileTriggerChange)
		if err == nil && !services.SiteFileApplied(unitResult.Outcome) {
			err = errors.New(perSitePHPKeptDetail(unitResult, nil))
		}
	}
	// 3. daemon-reload; the service restarts once on the new program (only
	// when it ran: a stopped one stays stopped) and is proven to answer.
	// R3a part 5: the security emergency's move of a site whose service its
	// lock stopped and disabled enables it again where the lock disabled it
	// and starts it where it ran before the lock, on the new version.
	resumed, enabled := !wasActive && req.OwnServiceStart, false
	var ownerNotes []string
	if err == nil && !wasActive && req.OwnServiceEnable {
		if out, enableErr := appUnitSystemctl(systemctlArgs("enable", unit)...); enableErr != nil {
			err = fmt.Errorf("systemctl enable %s: %v: %s", unit, enableErr, strings.TrimSpace(string(out)))
		} else {
			enabled = true
			// R3a fifth fix round (SF-a): the links the server's owner had
			// added by hand, recorded before the lock's disable, are put back
			// after this enable; the take's daemon-reload below reads them.
			_, note := perSitePHPPutBackOwnerLinks(req.SiteID)
			ownerNotes = append(ownerNotes, note)
		}
	}
	dropIn, ownerLinks := "", ""
	if err == nil {
		dropIn, ownerLinks, err = perSitePHPTake(ctx, req.SiteID, account.UID, unit, wasActive || resumed, perSitePHPServiceFor(write, account, caps), caps)
		// alpha.157 eleventh fix round: a link that could not be put back
		// keeps its record, so the take's enable tries it again and names it
		// in the same words: named once.
		if !containsString(ownerNotes, ownerLinks) {
			ownerNotes = append(ownerNotes, ownerLinks)
		}
	}
	if err == nil {
		log.Printf("site %d: its own PHP service moved from PHP %s to PHP %s", req.SiteID, from, to)
		if dropIn != "" {
			// R3a fourth fix round (minor 5): it runs on the new version with
			// the owner's drop-ins, its limits not confirmed (Apply's answer).
			configResult.Reason, configResult.Detail = transport.SiteFileReasonPerSitePHPDropIn, dropIn
			configResult.LimitsWhy = perSitePHPLimitsWhy(dropIn)
		}
		if note := joinNotes(ownerNotes...); note != "" {
			// First, so the bound never cuts it.
			configResult.Detail = boundedDetail(joinNotes(note, configResult.Detail), nil)
		}
		if !wasActive && !resumed {
			// R3a fix round (L-M6): a service that was not running was
			// switched and left stopped (CelikPanel does not start what was
			// stopped); the answer says so and the screen offers its start.
			configResult.ServiceActive = transport.SiteFileServiceActiveFalse
			log.Printf("site %d: its own PHP service was not running and stays stopped on PHP %s", req.SiteID, to)
		}
		return configResult, nil
	}
	// Put back: the previous version's files, daemon-reload, the service
	// started again as it was, proven. One this move started or enabled is
	// stopped and disabled again first, as the emergency's lock left it.
	var lockErr error
	if resumed || enabled {
		args := []string{"stop", unit}
		if enabled {
			args = []string{"disable", "--now", unit}
			// R3a fifth fix round (SF-a): the owner's links (put back above)
			// are recorded again before this disable removes them; the lock's
			// end puts them back with the service.
			ownerNotes = append(ownerNotes, perSitePHPRememberOwnerLinks(req.SiteID, to))
		}
		if out, stopErr := appUnitSystemctl(systemctlArgs(args...)...); stopErr != nil {
			lockErr = fmt.Errorf("systemctl %s: %v: %s", strings.Join(args, " "), stopErr, strings.TrimSpace(string(out)))
			if enabled {
				// R3a fifth fix round (minor 2): the put-back could not disable
				// it again, so it is left enabled on the locked version and may
				// start at the next boot; the answer says so, first, with the
				// one command.
				ownerNotes = append([]string{unit + " could not be disabled again, so it may start at the next boot on the locked PHP " + from +
					"; the server administrator runs sudo systemctl disable --now " + unit + " (" + lockErr.Error() + ")"}, ownerNotes...)
			}
		}
	}
	back := write
	back.Version = from
	backErr := errors.Join(lockErr, perSitePHPPutBack(ctx, req, account, back, wasActive, caps))
	configResult.Outcome, configResult.Reason = transport.SiteFileOutcomeFailed, transport.SiteFileReasonReloadFailed
	configResult.Detail = boundedDetail(joinNotes(joinNotes(ownerNotes...), "PHP "+to+": "+err.Error()), nil)
	configResult.Restore = transport.SiteFileRestoreConfirmed
	if backErr != nil {
		configResult.Restore = transport.SiteFileRestoreUnconfirmed
		return configResult, fmt.Errorf("switch the PHP service of site %d to PHP %s: %w; rollback incomplete: %v", req.SiteID, to, err, backErr)
	}
	return configResult, nil
}

// perSitePHPVersionLocked reads whether PHP `version` is under the security
// emergency's lock: its shared PHP-FPM service in the locked state (masked),
// read through the inspection the lock itself uses (inspectEmergencyUnits). A
// seam; it reads only.
var perSitePHPVersionLocked = func(version string) (bool, error) {
	units, err := inspectEmergencyUnits("php-fpm", version)
	if err != nil {
		return false, err
	}
	for _, unit := range units {
		if !perSitePHPUnit(unit.Unit) && unit.State.Masked {
			return true, nil
		}
	}
	return false, nil
}

// perSitePHPSwitchToLockedVersion refuses a switch to a version the security
// emergency's lock holds (R3a fifth fix round, minor 3), read while the
// switch holds the lock's mutex and before anything is written: ok is false
// and the refusal says why (the Panel words it as a version withdrawn for
// security when it holds a lock of that version; otherwise as a version its
// owner turned off, with this detail for administrators). A version whose
// state cannot be read is refused too, as unknown.
func perSitePHPSwitchToLockedVersion(siteID int, from, to string) (transport.SiteFileResult, bool) {
	code, why := perSitePHPLockedVersionRefusal(to)
	if code == "" {
		return transport.SiteFileResult{}, true
	}
	result := perSitePHPConfigResult(siteID)
	result.Outcome, result.Reason = transport.SiteFileOutcomeRefused, code
	if from == to {
		// R3a sixth fix round (SF-1): Apply beside the site's own version.
		result.Detail = boundedDetail(why+", so the site's own PHP service was not written again or started on it; nothing was changed", nil)
	} else {
		result.Detail = boundedDetail(why+", so the site's PHP stays on PHP "+from+"; nothing was changed", nil)
	}
	log.Printf("site %d: a change of its own PHP service to PHP %s was refused: %s", siteID, to, result.Detail)
	return result, false
}

// perSitePHPLockedVersionRefusal reads, under the security emergency lock's
// mutex, whether PHP `version` may not be enabled or started for a site's own
// PHP service (R3a sixth fix round, SF-1): its shared PHP-FPM service in the
// locked state (code SiteFileReasonPerSitePHPVersionLocked), or that state
// unreadable (PerSitePHPHostUnknown). "" when it may; why says what was read.
func perSitePHPLockedVersionRefusal(version string) (code, why string) {
	locked, err := perSitePHPVersionLocked(version)
	switch {
	case err != nil:
		return PerSitePHPHostUnknown, "whether PHP " + version + "'s shared service is masked on this server could not be read (" + err.Error() + ")"
	case locked:
		// R3a sixth fix round (minor 2): the Agent reads only that the shared
		// service is masked, not who masked it: the security emergency's lock
		// or the server's owner himself (the Panel knows whether it holds a
		// lock of the version, and words the refusal by that).
		return transport.SiteFileReasonPerSitePHPVersionLocked, "PHP " + version + "'s shared service is masked on this server (the security emergency's lock, or the server owner's own choice)"
	}
	return "", ""
}

// perSitePHPLimitsDetail is the detail of a site's own PHP service that runs
// and was not stopped while the sandbox proof could not confirm the site's
// limits (R3a fifth fix round, SF-b): what failed first, then the owner's
// files that are present and may be the cause.
func perSitePHPLimitsDetail(why string, kept []string) string {
	return "the site's limits and protection could not be confirmed (" + why + "); present and possibly the cause: " + strings.Join(kept, ", ")
}

// perSitePHPLimitsWhy is what failed, read back from such a detail ("" when
// the detail is not one).
func perSitePHPLimitsWhy(detail string) string {
	rest, ok := strings.CutPrefix(detail, "the site's limits and protection could not be confirmed (")
	if !ok {
		return ""
	}
	if at := strings.LastIndex(rest, "); present and possibly the cause: "); at >= 0 {
		return rest[:at]
	}
	return rest
}

// perSitePHPRewrite writes a site's own PHP service again at its version (a
// seam: writePerSitePHPServiceKeeping).
var perSitePHPRewrite = writePerSitePHPServiceKeeping

// applyPerSitePHPUnitFile writes a site's own PHP service's unit (D-031).
func applyPerSitePHPUnitFile(siteID int, text, trigger string) (transport.SiteFileResult, error) {
	unitFile := perSitePHPUnitFile(siteID)
	result, err := services.ApplyManagedSiteFile(services.ManagedSiteFile{
		Kind: perSitePHPUnitLedgerKind, Path: unitFile, HeaderPrefix: services.ManagedHeaderPrefixHash, Body: text,
		Trigger: trigger, RecordedSHA256: readSandboxLedger()[unitFile].RenderSHA256, IncludeDir: unitFile + ".d",
	}, nil, nil)
	if err == nil && services.SiteFileApplied(result.Outcome) {
		recordPerSitePHPLedger(unitFile, perSitePHPUnitLedgerKind, result.RenderSHA256)
	}
	return result, err
}

// perSitePHPTake makes systemd and the service take what was written:
// daemon-reload, then (when it ran) one restart and the proof. R3a fix round
// (L-S4): the unit's install section names the version's shared service, so
// the link to the previous version's service goes and, for an enabled unit,
// the new version's is made; a disabled unit stays disabled. R3a fourth fix
// round (SF-1): never reenable (its disable removes every link to the unit,
// the owner's too): only CelikPanel's own link in another version's .wants
// folder is removed, then daemon-reload once, then enable where the unit was
// enabled.
//
// R3a fourth fix round (minor 5): a sandbox proof refused while the unit runs
// with the owner's drop-ins gets Apply's treatment (third fix round S4, the
// same reading perSitePHPOwnerDropIns): the service is kept running and not
// put back for them; the answer (dropIn: "kept <drop-ins>; <the proof's
// reason>") says the site's limits are not confirmed, and the state read's
// line names them. Without drop-ins the refusal fails the take as before.
//
// R3a fifth fix round (SF-a): after its enable, the links the server's owner
// had added by hand and an earlier disable recorded are put back (then one
// daemon-reload); ownerLinks names those that could not be.
func perSitePHPTake(ctx context.Context, siteID, uid int, unit string, wasActive bool, service services.PerSitePHPService, caps sitesandbox.Caps) (dropIn, ownerLinks string, err error) {
	enabled := perSitePHPUnitFileState(unit) == "enabled"
	removePerSitePHPStaleVersionLinks(siteID, service.Version)
	if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
		return "", "", fmt.Errorf("systemctl daemon-reload: %v: %s", err, strings.TrimSpace(string(out)))
	}
	if enabled {
		if out, err := appUnitSystemctl(systemctlArgs("enable", unit)...); err != nil {
			return "", "", fmt.Errorf("systemctl enable %s: %v: %s", unit, err, strings.TrimSpace(string(out)))
		}
		made, note := perSitePHPPutBackOwnerLinks(siteID)
		ownerLinks = note
		if made {
			if out, err := appUnitSystemctl(systemctlArgs("daemon-reload")...); err != nil {
				ownerLinks = joinNotes(note, "systemctl daemon-reload after the server owner's links were put back: "+strings.TrimSpace(string(out)))
			}
		}
	}
	if !wasActive {
		return "", ownerLinks, nil
	}
	resetPerSitePHPStartCount(unit) // S1
	if out, err := appUnitSystemctl(systemctlArgs("restart", unit)...); err != nil {
		return "", ownerLinks, fmt.Errorf("systemctl restart %s: %v: %s (journalctl -u %s says why)", unit, err, strings.TrimSpace(string(out)), strings.TrimSuffix(unit, ".service"))
	}
	if proof := perSitePHPProve(ctx, service.Profile(), caps); !proof.OK {
		dropIns := perSitePHPOwnerDropIns(unit)
		if len(dropIns) == 0 {
			return "", ownerLinks, fmt.Errorf("%s: %s", proof.Code, proof.Detail)
		}
		// R3a fifth fix round (SF-b): what failed first (the drop-ins are
		// present and may be the cause).
		dropIn = boundedDetail(perSitePHPLimitsDetail(proof.Code+": "+proof.Detail, dropIns), nil)
		log.Printf("site %d: its own PHP service runs on PHP %s with the owner's settings beside it (%s); the site's limits and protection could not be confirmed with them; it was not stopped", siteID, service.Version, dropIn)
	}
	return dropIn, ownerLinks, perSitePHPAnswers(siteID, uid)
}

// perSitePHPUnitFileState is the unit's UnitFileState ("enabled",
// "disabled", ...; "" when it cannot be read). It reads only.
func perSitePHPUnitFileState(unit string) string {
	out, err := appUnitSystemctl(systemctlArgs("show", unit, "--property=UnitFileState", "--value")...)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// perSitePHPPutBack writes the previous version's configuration and unit
// again and makes the service take them.
func perSitePHPPutBack(ctx context.Context, req transport.SitePoolRequest, account serviceAppAccount, back perSitePHPRequest, wasActive bool, caps sitesandbox.Caps) error {
	var errs []error
	if result, err := services.ApplyManagedSiteFile(services.PerSitePHPConfigFileForSwitch(req, back.Version, account.Home, account.GID), nil, nil); err != nil {
		errs = append(errs, err)
	} else if !services.SiteFileApplied(result.Outcome) {
		errs = append(errs, errors.New(perSitePHPKeptDetail(result, nil)))
	}
	service := perSitePHPServiceFor(back, account, caps)
	if text, err := services.RenderPerSitePHPUnit(service); err != nil {
		errs = append(errs, err)
	} else if result, err := applyPerSitePHPUnitFile(req.SiteID, text, transport.SiteFileTriggerChange); err != nil {
		errs = append(errs, err)
	} else if !services.SiteFileApplied(result.Outcome) {
		errs = append(errs, errors.New(perSitePHPKeptDetail(result, nil)))
	}
	if len(errs) == 0 {
		// A put-back that runs with the owner's drop-ins is a put-back that
		// worked (minor 5); perSitePHPTake logged it.
		_, ownerLinks, err := perSitePHPTake(ctx, req.SiteID, account.UID, services.PerSitePHPUnit(req.SiteID), wasActive, service, caps)
		errs = append(errs, err)
		if ownerLinks != "" {
			// The put-back worked; the links not put back are named (SF-a).
			log.Printf("site %d: the previous PHP version's files are back; %s", req.SiteID, ownerLinks)
		}
	}
	return errors.Join(errs...)
}

// perSitePHPConfigResult is the configuration's classification (a read).
func perSitePHPConfigResult(siteID int) transport.SiteFileResult {
	result, _, _ := services.InspectManagedSiteFile(services.ManagedSiteFile{
		Kind: transport.SiteFileKindPHPPool, Path: services.PerSitePHPConfigPath(siteID), HeaderPrefix: services.ManagedHeaderPrefixINI,
	})
	return result
}

// perSitePHPErrorCode is the code of a writer's error ("" for another).
func perSitePHPErrorCode(err error) string {
	var failed *perSitePHPError
	if errors.As(err, &failed) {
		return failed.Code
	}
	return PerSitePHPNotStarted
}
