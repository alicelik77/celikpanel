package services

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// R3-0's "no writer", which R3a (2 Dec 2026) turns into "only the listed paths
// write": nothing but the functions listed in intendedWriters and
// perSiteReferences (each with why) writes a per-site PHP unit, a per-site PHP
// configuration or the per-site socket into a site's record or vhost. R3a's
// writers are a new PHP site's creation, the changes of such a site and a
// site with no PHP pool changed to PHP; an old-form site is never given the
// new form by them. Proved on the source, the
// way the lane's other "only this function writes X" tests are, with three
// nets:
//
//  1. The new form's names (/etc/celikpanel-php, /run/celikphp, a
//     celikphp-<number> unit) are spelled as text in one file only,
//     internal/services/site_php_form.go, which defines the readers' helpers.
//  2. No function that uses those helpers (or the per-site form's wire value)
//     also calls anything that writes a file, runs a program or writes the
//     database (writePrimitives), except the one intended exception below.
//     This net sees a writer only when the per-site name and the write are in
//     the SAME function: a helper that returns a per-site path and another
//     function that writes it pass it.
//  3. The second net (fix round, 2 Dec 2026) closes that gap the cheap way:
//     every function and package-level declaration outside site_php_form.go
//     that refers to a per-site helper, or reads where a site's PHP runs
//     (SitePHPPlaceOf, the Panel's sitePHPPlace, whose place carries the
//     per-site socket, unit and configuration path), is listed below with
//     why. A new reference anywhere - the first half of a split writer - fails
//     until a reviewer lists it; a listed one that is gone fails too, so the
//     list stays what is true.
//
// Hiçbir şey yeni biçimi yazmaz: adları tek dosyada; onları kullanan hiçbir
// işlev yazmaz; onlara başvuran her işlev aşağıda gerekçesiyle listelidir.

// perSiteFormNames are the identifiers that reach the new form.
var perSiteFormNames = map[string]bool{
	"PerSitePHPSocketPath": true, "PerSitePHPConfigPath": true, "PerSitePHPUnit": true,
	"PerSitePHPConfigDir": true, "PerSitePHPSocketRoot": true, "PerSitePHPUnitPrefix": true,
	"PerSitePHPUnitFileDir": true, "PerSitePHPConfigSiteID": true, "SetPerSitePHPConfigDirForTest": true,
	"perSitePHPConfigDir": true, "SitePHPFormPerSite": true, "perSitePHPUnitsOfVersion": true,
	"perSitePHPUnitDir": true, "readPerSitePHPConfig": true, "perSitePoolSection": true,
	"perSitePHPUnit": true, "PerSitePHPUnitSiteID": true, "PerSitePHPSocketSiteID": true,
	"emergencyLockedStateOf": true, "perSitePHPServiceFiles": true, "perSitePoolListensOnItsOwnSocket": true,
	// R3a part 5: the seam of a version's units and the list of all of them.
	"perSitePHPVersionUnits": true, "perSitePHPServiceUnits": true,
	// R3a second fix round (N-B1): where the master listens, and the read of
	// an earlier build's configuration; alpha.157 seventh fix round: the
	// site's socket folder (the unit's ReadWritePaths=, no runtime folder).
	"PerSitePHPListenPath": true, "PerSitePHPSocketFolder": true, "PerSitePHPConfigListensEarlier": true,
}

// placeReaders read where a site's PHP runs: the shared form's writers use
// them for the pool's name (and are refused before writing for a per-site
// site, which the Panel's tests prove), so they are not in the first list;
// the second net lists every function that uses them.
var placeReaders = map[string]bool{"SitePHPPlaceOf": true, "sitePHPPlace": true, "SitePHPFormOf": true}

// writePrimitives are calls that write a file, run a program or write the
// database (checked against the code on 2 Dec 2026: each exists).
var writePrimitives = map[string]bool{
	"WriteFile": true, "Create": true, "OpenFile": true, "Rename": true, "Remove": true, "RemoveAll": true,
	"MkdirAll": true, "Mkdir": true, "Symlink": true, "Link": true, "Chmod": true, "Chown": true, "Lchown": true,
	"writePrivateFile": true, "writeUnitBytes": true, "atomicWriteManagedConfig": true, "deleteManagedConfigLocked": true,
	"ApplyManagedSiteFile": true, "applySitePoolLocked": true, "removeManagedConfigFile": true,
	"Command": true, "CommandContext": true, "serviceMutationCommand": true, "runServiceMutationCombinedOutput": true,
	"appUnitSystemctl": true, "emergencySystemctl": true, "siteMoveCall": true,
	"ExecContext": true, "Exec": true, "setSetting": true,
}

// intendedWriters is the ONE intended exception of net 2: the security
// emergency's lock of a PHP version stops the version's sites' own PHP
// services and its unlock starts again only those that ran before, through
// the emergency's own systemctl seam (emergencySystemctl). It never masks,
// writes or removes them (TestSecurityEmergencyStopReachesTheVersionsPerSitePHPServices).
var intendedWriters = map[string]string{
	"cmd/agent/security_emergency.go:SetEmergencyUnitLockV1": "the security emergency stops and disables celikphp-*, and enables and starts again only what it stopped (never masks, writes or removes them)",
	// R3a part 2: the one writer of a site's own PHP service and its undo, and
	// the deletion's removal (TestASitesPHPServiceIsWrittenStartedAndProvenBeforeItsSocketIsGiven,
	// TestEveryFailureOfTheWriterLeavesNoHalfMadeService, TestADeletedSiteNeverLeavesItsPHPServiceRunning).
	// R3a fix round (L-S2): writePerSitePHPService only calls this one now.
	"cmd/agent/site_php_service.go:writePerSitePHPServiceKeeping": "writes, starts and proves a site's own PHP service (one recoverable operation; an owner's file kept only on Apply of the same version)",
	"cmd/agent/site_php_service.go:perSitePHPUndo":                "takes back only what one writer operation wrote",
	"cmd/agent/site_php_service.go:removePerSitePHPService":       "a site deletion stops, disables and removes the site's own PHP service",
	// R3a part 4: every change of such a site touches that site's service
	// alone (TestEveryChangeOfASiteWithItsOwnPHPReloadsOnlyThatService,
	// TestAVersionSwitchOfASitesOwnPHPServiceIsPutBackOnFailure).
	"cmd/agent/site_php_service_change.go:reloadPerSitePHPService": "reloads one site's own PHP service while it runs",
	"cmd/agent/site_php_service_change.go:switchPerSitePHPService": "moves one site's own PHP service to another version (checked first, put back on failure)",
	"cmd/agent/site_php_service_change.go:perSitePHPPutBack":       "writes the previous version's files of one site's service back",
	"internal/services/site_php_service.go:ApplyPerSitePHPConfig":  "writes one site's own PHP configuration under D-031 (owner's change kept)",
	// R3a part 5: the server's own PHP events reach the version's sites' own
	// services (TestAServerPHPChangeReloadsTheVersionsOwnServicesOneByOne), and
	// the read of their states runs systemctl show, a program, so the net
	// counts it (TestASitesOwnPHPServiceThatDoesNotRunIsAProblemsLine).
	"cmd/agent/site_php_service_events.go:reloadPerSitePHPServicesOfVersion": "reloads (restarts once on refusal) each running site's own service of a version after its server settings changed",
	"cmd/agent/site_php_service_state.go:readPerSitePHPServiceStates":        "runs systemctl show only (a read; it starts, stops and writes nothing)",
	// R3a third fix round (S1): before CelikPanel restarts a version's shared
	// service, the version's sites' own services have their start count
	// cleared, nothing else (TestTheProductsOwnRestartsClearTheStartCountFirst).
	"cmd/agent/site_php_service_events.go:beforeSharedPHPRestart": "runs systemctl reset-failed on each site's own service of a version before CelikPanel restarts its shared service (starts, stops and writes nothing)",
	// R3a fix round (L-B1, A-M7): the writer's precondition makes or repairs
	// the configurations' folder root:root 0711 (TestTheConfigurationFolderIsPassableUnderTheAgentsUmask).
	"cmd/agent/site_php_service.go:ensurePerSitePHPConfigDir": "makes the per-site configurations' folder root:root 0711, or repairs a root folder's mode (the writer's precondition)",
	// R3a fourth fix round (SF-1): Apply and a switch remove only CelikPanel's
	// own stale link of the unit in another PHP version's .wants folder
	// (TestApplyRemovesOnlyItsOwnStaleVersionLink).
	"cmd/agent/site_php_service.go:removePerSitePHPStaleVersionLinks": "removes CelikPanel's own stale link of one site's unit in another PHP version's .wants folder (a link to the unit's own file only)",
	// R3a fifth fix round (SF-a): the links the server's owner made by hand
	// are recorded before a disable and put back after an enable
	// (TestALockAndItsEndKeepTheOwnersLinks).
	"cmd/agent/site_php_owner_links.go:perSitePHPRememberOwnerLinks": "writes the Agent's root-only record of the owner's links to one site's unit before a disable (no unit, no link changed)",
	"cmd/agent/site_php_owner_links.go:perSitePHPPutBackOwnerLinks":  "makes again, after an enable, each recorded owner's link that is absent (in a real folder only), then removes the record",
}

// perSiteReferences is net 3's list: every function (file:function, or
// file:<package> for a package-level declaration) outside
// internal/services/site_php_form.go that refers to a per-site helper or a
// place reader, and why it may.
var perSiteReferences = map[string]string{
	// The Agent's reads of the new form.
	"cmd/agent/php_advanced_rpc.go:GetPHPPoolConfig":              "reads the pool section of the site's own configuration for the pool page",
	"cmd/agent/restart_needs.go:restartInterruption":              "counts a celikphp-<id> unit as PHP (read)",
	"cmd/agent/site_account_scope_linux.go:<package>":             "recognises a per-site unit's name among the units that run as a site's account, to read its slice (read)",
	"cmd/agent/security_emergency.go:emergencyPHPUnits":           "names the version's per-site units for the emergency (read of their unit files)",
	"cmd/agent/security_emergency.go:emergencyLockedStateOf":      "the state a lock leaves a per-site unit in (not masked)",
	"cmd/agent/security_emergency.go:SetEmergencyUnitLockV1":      "the intended exception (intendedWriters)",
	"cmd/agent/site_php_form.go:<package>":                        "the seam of the per-site units' folder",
	"cmd/agent/site_php_form.go:perSitePHPServiceFiles":           "reads whether the site's own service's two files are there (Lstat)",
	"cmd/agent/site_php_form.go:perSitePHPUnit":                   "recognises a per-site unit's name",
	"cmd/agent/site_php_form.go:perSitePHPUnitsOfVersion":         "lists the per-site units of a version (read)",
	"cmd/agent/site_pool_rpc.go:InspectSitePool":                  "answers whether the site's own service is there (read)",
	"cmd/agent/vhost_rpc.go:validatePHPSocket":                    "accepts the site's own socket for its own number only",
	"internal/services/php_pool_manager.go:GetPerSitePoolConfig":  "reads the site's own configuration for the pool page",
	"internal/services/site_php_settings.go:ReadSitePHPSettings":  "reads the site's own configuration for the PHP settings screen",
	"internal/services/site_pool_file.go:InspectSitePool":         "classifies the site's own configuration (read)",
	"internal/services/site_pool_file.go:inspectPerSitePHPConfig": "classifies the site's own configuration (read)",
	"internal/services/site_pool_file.go:perSitePHPRefused":       "the Agent's refusal of every write for such a site",
	"internal/services/site_pool_file.go:perSitePHPWriteRefused":  "the Agent's refusal of every write for such a site",
	"internal/services/site_pool_file.go:validateSitePoolRequest": "accepts the per-site form's wire value",
	"internal/transport/site_files.go:<package>":                  "defines the per-site form's wire value",
	// The account-file repair: which running units' view step follows the
	// unit in its record.
	"cmd/agent/site_account_view_repair.go:accountViewRecordedKind": "recognises a per-site unit's name (a name check; no file, unit or database is written)",
	// R3a part 1: the pure renders of a site's own PHP service (no write).
	"internal/services/site_php_service.go:Profile":              "the unit's sandbox profile (render)",
	"internal/services/site_php_service.go:RenderPerSitePHPUnit": "renders the unit's text (no write)",
	"internal/services/site_php_service.go:perSitePHPConfigBody": "renders the configuration's text (no write)",
	"internal/services/site_php_service.go:perSitePHPConfigFile": "the configuration as a managed file (no write; the writer applies it)",
	// R3a part 2: the Agent's writer and removal (intendedWriters) and their helpers.
	"cmd/agent/site_php_service.go:<package>":                     "the seam of the services' socket folders",
	"cmd/agent/site_php_service.go:perSitePHPUnitFile":            "the unit's file of a site number (path only)",
	"cmd/agent/site_php_service.go:perSitePHPAnswers":             "pings the site's own socket (read)",
	"cmd/agent/site_php_service.go:writePerSitePHPServiceKeeping": "the writer (intendedWriters); writePerSitePHPService calls it and names no form itself",
	"cmd/agent/site_php_service.go:perSitePHPUndo":                "the writer's undo (intendedWriters)",
	"cmd/agent/site_php_service.go:removePerSitePHPService":       "the deletion's removal (intendedWriters)",
	// R3a part 3: a new PHP site's creation decides its form (a read) and
	// gives its vhost its own socket; the writer above writes the service
	// (TestANewPHPSiteGetsItsOwnPHPServiceBeforeItsVhostNamesIt).
	"cmd/agent/site_php_service.go:createSitePHPForm": "a new PHP site's form: its own socket for its vhost where the host holds one (read, no write)",
	// R3a part 4: the changes of such a site (intendedWriters) and their helpers.
	"cmd/agent/site_pool_rpc.go:ApplySitePool":                     "sends a per-site site's change to its own service's path",
	"cmd/agent/site_php_service_change.go:applyPerSitePHPPool":     "routes a per-site site's change (gone: refused)",
	"cmd/agent/site_php_service_change.go:perSitePHPGone":          "the refusal of a change of a service that is gone",
	"cmd/agent/site_php_service_change.go:reloadPerSitePHPService": "the reload (intendedWriters)",
	"cmd/agent/site_php_service_change.go:switchPerSitePHPService": "the version switch (intendedWriters)",
	"cmd/agent/site_php_service_change.go:perSitePHPPutBack":       "the switch's put-back (intendedWriters)",
	"cmd/agent/site_php_service_change.go:perSitePHPConfigResult":  "classifies the site's own configuration (read)",
	"internal/services/site_php_service.go:ApplyPerSitePHPConfig":  "the configuration's write (intendedWriters)",
	// The Panel's reads and refusals.
	"cmd/panel/domain_php_handlers.go:handleDomainPHPSettings": "reads the place for the pool's name and the version choice's refusal or way out",
	"cmd/panel/domain_php_handlers.go:handleDomainPHPPool":     "reads the place for the read's and the save's way out of a service that is gone",
	"cmd/panel/security_emergency_run.go:moveSitePHPVersion":   "reads the place for the pool's name (refused for a per-site site)",
	"cmd/panel/security_emergency_run.go:emergencyLockText":    "names per-site units apart in the lock's result line",
	"cmd/panel/security_emergency_run.go:emergencyUnlockText":  "names per-site units the unlock left stopped apart in its result line (read)",
	"cmd/panel/site_config_files.go:sitePoolRequest":           "sends the form the record names (reads and refusals)",
	"cmd/panel/site_config_files.go:applySitePool":             "refuses a write whose form is not the record's; sends a per-site site's write with its slice",
	"cmd/panel/site_config_files.go:inspectOtherSiteFile":      "offers a per-site site's file only the actions that are true for it (sitePHPOwnConfigActions)",
	"cmd/panel/site_php_form.go:sitePHPOwnServiceAdminWords":   "names the unit and the commands that show it in an administrator's refusal",
	"cmd/panel/site_php_form.go:sitePHPPlace":                  "the Panel's place reader",
	"cmd/panel/site_php_form.go:sitePHPWireForm":               "the wire form of a place",
	"cmd/panel/site_php_form.go:phpPoolConfigRequest":          "the pool page's read of a place",
	"cmd/panel/site_php_form.go:poolConfigRequestFor":          "the pool page's read of a place",
	"cmd/panel/site_php_form.go:sitePHPSettingsSite":           "the PHP settings screen's read of a place",
	// R3a part 5: the server's own events and the reads they need.
	"cmd/agent/security_emergency.go:inspectEmergencyUnits":                  "reads whether a per-site unit is disabled (read)",
	"cmd/agent/security_emergency.go:emergencyUnlockFrom":                    "takes an earlier release's lock of a per-site unit as locked (read)",
	"cmd/agent/site_php_service_events.go:<package>":                         "the seam of a version's per-site units",
	"cmd/agent/site_php_service_events.go:reloadPerSitePHPServicesOfVersion": "the reload after a server change (intendedWriters)",
	"cmd/agent/site_php_service_events.go:beforeSharedPHPRestart":            "clears the start count of a version's per-site units before CelikPanel restarts the shared service (intendedWriters)",
	"cmd/agent/site_php_service_state.go:perSitePHPServiceUnits":             "lists the per-site units' files (read)",
	"cmd/agent/site_php_service_state.go:readPerSitePHPServiceStates":        "reads the per-site units' states (intendedWriters: systemctl show)",
	"cmd/panel/security_emergency_run.go:emergencySiteOwnPHPBefore":          "reads the lock's before-image of a site's own service for the move",
	"cmd/panel/site_php_service_problems.go:sitePHPServiceProblemLines":      "compares a site's record with its own socket for the Problems line (read)",
	// 10 Dec 2026: the address block step lists the per-site units beside the
	// programs' and adds the one IPAddressDeny= line in place to CelikPanel's
	// own unchanged unit (sealed again; never the configuration, never a
	// restart; TestTheAddressBlockStepAddsTheLineInPlaceAndRestartsNothing).
	"cmd/agent/site_address_block.go:addressBlockUnits": "lists the per-site units' files beside the programs' for the address block step (read; the line is added in place, nothing restarted)",
	// Fix round 1 (11 Dec 2026): the step takes a site's own PHP service's
	// lock as the PHP writers do (the site's), by the unit's name; read only.
	"cmd/agent/site_address_block.go:addressBlockUnitLock": "maps a site's own PHP service's unit name to its site's lock, the one the PHP writers take (read; no form is written)",
	// R4b (16 Dec 2026): the site view step keeps the names of units its
	// restart left not running; it accepts only a unit name of the site units
	// (a read of the name, no form written; the unit itself is brought to the
	// view in place through addressBlockUnits' list).
	"cmd/agent/site_view_step.go:readSiteViewRecord": "accepts a recorded name only if it is a site unit's, a per-site PHP unit's among them (read of the name; no form is written)",
	// R3a part 6: the site's PHP page names the site's own service (its unit
	// to the administrator only) and says when it does not run.
	"cmd/panel/domain_php_handlers.go:withOwnService": "names the site's own service on its PHP page (read; the unit to the administrator only)",
	// R3a (B): a site's type changed to PHP gets its own PHP service through
	// the Agent's writer (the version choice of such a site), and its record
	// the socket once that service answers; a change away removes it
	// (TestASiteChangedToPHPGetsItsOwnPHPServiceThroughTheSameWriter).
	"cmd/panel/hosting_php_own_service.go:ensureHostingOwnPHPService": "sends the switch to PHP to the Agent's writer of the site's own service",
	"cmd/panel/hosting_php_own_service.go:hostingHasOwnPHPService":    "reads whether the record names the site's own socket",
	"cmd/panel/hosting_transition.go:transitionHostingWithPolicy":     "records the site's own socket once its service was written and answers",
	// R3a second part: the catalogue's and the WordPress tools' commands of
	// such a site run as its tool step (TestCatalogStepRunsAsTheSitesToolStep,
	// TestCatalogStepOfAnEarlierFormSiteKeepsItsRunner).
	"cmd/agent/site_tool_step.go:<package>": "siteToolNewForm reads whether the site's own service's files or their record are there (read)",
	// R3a fix round (L-S3, A-M6): a step is refused when the site's own
	// service's files were there when the operation began and are gone now.
	"cmd/agent/site_tool_step.go:runSiteToolStep": "reads whether the site's own service's two files are still there (Lstat) before a tool step; the step runs in celiktool-<id> and writes nothing of the form",
	// R3a second fix round: M-2 ties a change's site number to the proved
	// account by the number's unit file (TestAChangeNamingAnotherSitesNumberIsRefusedByThatSitesUnitFile);
	// M-3 refuses a tool step the Panel records in the site's own service when
	// the server holds none of it (TestACatalogueStepOfASiteRecordedInItsOwnServiceIsRefusedWhenTheServerHoldsNone).
	"cmd/agent/site_php_service_change.go:perSitePHPIdentityRefused":   "the refusal of a change whose site is not the account's (no write)",
	"cmd/agent/site_php_service_change.go:perSitePHPUnitUsersAndHomes": "reads the site number's unit file for its User= and bound home (read; perSitePHPUnitIdentityMismatch calls it)",
	"cmd/agent/site_tool_step.go:decideSiteToolForm":                   "decides a tool step's runner from the server and the Panel's record (read)",
	"cmd/panel/app_catalog_handlers.go:sitePHPRecordWireForm":          "the wire form of a site's recorded socket for the tool requests (read)",
	// R3a fix round: the writer's folder precondition (intendedWriters) and
	// the sites' helper's root step and readers' check of the socket folder
	// (no write but the folder's owner and mode in the step, which the unit
	// itself runs: TestThePHPSocketStepRefusesEverythingElse).
	"cmd/agent/site_php_service.go:ensurePerSitePHPConfigDir":          "the configurations' folder (intendedWriters)",
	"internal/sandboxbind/php_socket_linux.go:Lock":                    "the unit's own root step: gives its socket folder to root after checking it (run by systemd, never by the Agent)",
	"internal/sandboxbind/php_socket_linux.go:phpSocketLockMain":       "names the unit in the step's journal line",
	"internal/sandboxbind/php_socket_linux.go:ProductionPHPSocketLock": "the step's runtime root (read)",
	// alpha.157 seventh fix round: the unit's own root step before the master
	// starts makes the socket folders systemd no longer makes
	// (TestThePrepareStepMakesTheFoldersAndGivesOnlyTheListeningFolderToTheAccount).
	"internal/sandboxbind/php_socket_linux.go:Prepare":              "the unit's own root step: makes and empties its socket folders and gives the listening one to the account (run by systemd, never by the Agent)",
	"internal/sandboxbind/php_socket_linux.go:phpSocketPrepareMain": "names the unit in the step's journal line",
	// R3a second fix round (N-B1): the state read's seam of an earlier
	// build's configuration (a bounded read of the file; no write).
	"cmd/agent/site_php_service_state.go:<package>": "the seam that reads whether a configuration still listens at the published path (read)",
	// R3a fourth fix round (SF-1): CelikPanel's own stale version link.
	"cmd/agent/site_php_service.go:removePerSitePHPStaleVersionLinks": "removes CelikPanel's own stale link of one site's unit (intendedWriters)",
	// R3a fifth fix round (SF-a): the owner's links to a site's unit.
	"cmd/agent/site_php_owner_links.go:perSitePHPOwnerLinksPath":     "the record's path of a site number (path only)",
	"cmd/agent/site_php_owner_links.go:perSitePHPOwnerLinkFolders":   "reads which folders hold an owner's link to the unit (read)",
	"cmd/agent/site_php_owner_links.go:readPerSitePHPOwnerLinks":     "reads the record (read)",
	"cmd/agent/site_php_owner_links.go:perSitePHPOwnerLinkCommand":   "names the command the server's owner runs (no write)",
	"cmd/agent/site_php_owner_links.go:perSitePHPUnnamedOwnerLinks":  "names the owner's links in folders the pattern does not admit (no write)",
	"cmd/agent/site_php_owner_links.go:perSitePHPRememberOwnerLinks": "records the owner's links before a disable (intendedWriters)",
	"cmd/agent/site_php_owner_links.go:perSitePHPPutBackOwnerLinks":  "puts the owner's links back after an enable (intendedWriters)",
	// R3a fifth fix round (minor 3): the switch's read of whether the
	// security emergency's lock holds the version it moves to.
	"cmd/agent/site_php_service_change.go:<package>": "the seam that reads whether the version switched to is under the security emergency's lock (read)",
}

var perSiteFormLiteral = regexp.MustCompile(`/etc/celikpanel-php($|/)|/run/celikphp($|/)|celikphp-($|%|[0-9])`)

// perSiteFormDefinitions is the one file that defines the new form's names.
const perSiteFormDefinitions = "internal/services/site_php_form.go"

func TestNothingInThisReleaseWritesThePerSitePHPForm(t *testing.T) {
	root := filepath.Join("..", "..")
	var scanned int
	referenced := map[string]bool{}
	for _, tree := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, tree), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			scanned++
			ast.Inspect(file, func(node ast.Node) bool {
				lit, ok := node.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return true
				}
				value, err := strconv.Unquote(lit.Value)
				if err != nil {
					value = lit.Value
				}
				if perSiteFormLiteral.MatchString(value) && rel != perSiteFormDefinitions {
					t.Errorf("%s: the per-site PHP form is spelled outside site_php_form.go: %q", fset.Position(lit.Pos()), value)
				}
				return true
			})
			for _, decl := range file.Decls {
				var body ast.Node
				key := rel + ":<package>"
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Body == nil {
						continue
					}
					body, key = d.Body, rel+":"+d.Name.Name
				case *ast.GenDecl:
					body = d
				default:
					continue
				}
				usesForm, refers, writes := false, false, []string{}
				ast.Inspect(body, func(node ast.Node) bool {
					switch n := node.(type) {
					case *ast.Ident:
						if perSiteFormNames[n.Name] {
							usesForm, refers = true, true
						}
						if placeReaders[n.Name] {
							refers = true
						}
					case *ast.CallExpr:
						name := ""
						switch callee := n.Fun.(type) {
						case *ast.Ident:
							name = callee.Name
						case *ast.SelectorExpr:
							name = callee.Sel.Name
						}
						if writePrimitives[name] {
							writes = append(writes, name)
						}
					}
					return true
				})
				if usesForm && len(writes) > 0 && intendedWriters[key] == "" {
					t.Errorf("%s uses the per-site PHP form and calls %v", key, writes)
				}
				if refers && rel != perSiteFormDefinitions {
					referenced[key] = true
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if scanned < 500 {
		t.Fatalf("only %d source files were scanned", scanned)
	}
	var unlisted, stale []string
	for key := range referenced {
		if perSiteReferences[key] == "" {
			unlisted = append(unlisted, key)
		}
	}
	for key := range perSiteReferences {
		if !referenced[key] {
			stale = append(stale, key)
		}
	}
	sort.Strings(unlisted)
	sort.Strings(stale)
	for _, key := range unlisted {
		t.Errorf("%s refers to the per-site PHP form or a site's PHP place and is not in the reviewed list (perSiteReferences): a reader is listed with why; a writer of the new form does not belong in this release", key)
	}
	for _, key := range stale {
		t.Errorf("%s is listed but no longer refers to the per-site PHP form", key)
	}
}
