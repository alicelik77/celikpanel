package services

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// A site's PHP-FPM pool file under D-031 (second step, 2026-10-11).
//
// The file is INI, so its render header is a ";" comment line:
//
//	; celikpanel-render v2 sha256=<SHA-256 of every byte after this line>
//
// CelikPanel's text is the pool's identity (the site's system user, this
// host's socket for the version, the web server's account owning it, 0660)
// and the process-manager settings. No database column holds those settings:
// the pool page reads them from the file. So CelikPanel's text for an
// operation takes them from the request (a pool save), else from CelikPanel's
// own held text beside the file (<file>.celikpanel-pending, whose header
// verifies), else from the values the file carries for those keys, else the
// defaults, clamped as a save clamps them. PHP-FPM has no include mechanism
// for a pool; the owner's directives are supported in place: a file with
// CelikPanel's header and lines CelikPanel does not render is owner-edited,
// kept, and the page's difference shows exactly those lines. No save or switch
// drops them silently again.
//
// Havuz dosyası INI'dir; başlığı ";" yorum satırıdır. Sahibin yönergeleri
// dosyanın içinde desteklenir: başlıklı ve Panel'in üretmediği satırları olan
// dosya sahibin düzenlemesidir, korunur ve fark tam o satırları gösterir.

// poolValues are the process-manager settings of a pool.
type poolValues struct {
	pm                                                         string
	maxChildren, startServers, minSpare, maxSpare, maxRequests int
}

func defaultPoolValues() poolValues {
	return poolValues{pm: "dynamic", maxChildren: 5, startServers: 2, minSpare: 1, maxSpare: 3, maxRequests: 500}
}

// clamped bounds the values as a pool save always has (UpdatePoolConfig).
func (v poolValues) clamped() poolValues {
	if !validPMModes[v.pm] {
		v.pm = "dynamic"
	}
	v.maxChildren = clamp(v.maxChildren, 1, 200, 5)
	v.startServers = clamp(v.startServers, 1, v.maxChildren, 2)
	v.minSpare = clamp(v.minSpare, 1, v.maxChildren, 1)
	v.maxSpare = clamp(v.maxSpare, v.minSpare, v.maxChildren, 3)
	v.maxRequests = clamp(v.maxRequests, 1, 100000, 500)
	return v
}

func poolValuesFromRequest(request transport.SitePoolValues, fallback poolValues) poolValues {
	values := poolValues{
		pm: request.PM, maxChildren: request.PMMaxChildren, startServers: request.PMStartServers,
		minSpare: request.PMMinSpareServers, maxSpare: request.PMMaxSpareServers, maxRequests: request.PMMaxRequests,
	}
	if values.pm == "" {
		values.pm = fallback.pm
	}
	return values.clamped()
}

// poolValuesIn reads the process-manager keys a file carries (the last line
// of each wins, as in PHP-FPM); a key that is absent or not a number keeps the
// default. found says whether any key was read.
func poolValuesIn(content []byte) (poolValues, bool) {
	values := defaultPoolValues()
	found := false
	for _, raw := range strings.Split(string(content), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "[") {
			continue
		}
		key, value, ok := configPair(line)
		if !ok {
			continue
		}
		number, numberErr := strconv.Atoi(value)
		switch key {
		case "pm":
			values.pm, found = value, true
		case "pm.max_children":
			if numberErr == nil {
				values.maxChildren, found = number, true
			}
		case "pm.start_servers":
			if numberErr == nil {
				values.startServers, found = number, true
			}
		case "pm.min_spare_servers":
			if numberErr == nil {
				values.minSpare, found = number, true
			}
		case "pm.max_spare_servers":
			if numberErr == nil {
				values.maxSpare, found = number, true
			}
		case "pm.max_requests":
			if numberErr == nil {
				values.maxRequests, found = number, true
			}
		}
	}
	return values, found
}

// poolValuesWritten reads the values of a file in the exact form the earlier
// releases wrote (legacyPoolFormat), unclamped, so the legacy text can be
// rendered again from them. ok is false for any other form.
func poolValuesWritten(content []byte) (poolValues, bool) {
	lines := strings.Split(string(content), "\n")
	if len(lines) != 15 || lines[14] != "" {
		return poolValues{}, false
	}
	value := func(index int, key string) (string, bool) {
		prefix := key + " = "
		if !strings.HasPrefix(lines[index], prefix) {
			return "", false
		}
		return lines[index][len(prefix):], true
	}
	number := func(index int, key string) (int, bool) {
		text, ok := value(index, key)
		if !ok {
			return 0, false
		}
		parsed, err := strconv.Atoi(text)
		return parsed, err == nil && strconv.Itoa(parsed) == text
	}
	var values poolValues
	var ok [6]bool
	values.pm, ok[0] = value(7, "pm")
	values.maxChildren, ok[1] = number(8, "pm.max_children")
	values.startServers, ok[2] = number(9, "pm.start_servers")
	values.minSpare, ok[3] = number(10, "pm.min_spare_servers")
	values.maxSpare, ok[4] = number(11, "pm.max_spare_servers")
	values.maxRequests, ok[5] = number(12, "pm.max_requests")
	for _, each := range ok {
		if !each {
			return poolValues{}, false
		}
	}
	return values, true
}

// sitePoolIdentity is the pool identity CelikPanel writes for a site on this
// host (alpha.82's creation identity).
func sitePoolIdentity(version, poolName, username string) poolIdentity {
	account := phpWebServerAccount()
	return poolIdentity{
		user: username, group: username, listen: PHPFPMSocketPath(version, poolName),
		listenOwner: account, listenGroup: account, listenMode: "0660",
	}
}

// SitePoolBody is CelikPanel's text of a site's pool (the body under the
// header): a comment that says what the file is, then the pool.
func sitePoolBody(poolName string, identity poolIdentity, values poolValues, uploadsOff bool, settings string) string {
	body := "; The PHP-FPM pool of " + poolName + ", written by CelikPanel. A line you add or change here is kept:\n" +
		"; CelikPanel then shows the difference and asks before writing this file again.\n" +
		"; Buraya eklediğiniz ya da değiştirdiğiniz satır korunur; CelikPanel yeniden yazmadan önce sorar.\n" +
		legacyPoolText(poolName, identity, values)
	// alpha.128: the site's own PHP values (site_php_settings.go), only when
	// it has some, so a pool without them stays byte-identical.
	body += settings
	if uploadsOff {
		body += poolUploadsOffComment + poolUploadsOffLine + "\n"
	}
	return body
}

// The disk of the site's subscription is full (alpha.118, D-044): PHP takes
// no uploaded file; the line goes away when a measurement is under the limit.
const (
	poolUploadsOffComment = "; The disk space of this subscription is full: uploads are off until it is under its limit.\n" +
		"; Aboneliğin disk alanı dolu: sınırın altına inene dek yükleme kapalı.\n"
	poolUploadsOffLine = "php_admin_flag[file_uploads] = off"
)

// poolUploadsOff reads whether CelikPanel's text of a pool turns uploads off.
func poolUploadsOff(content []byte) bool {
	for _, line := range strings.Split(string(content), "\n") {
		if strings.TrimSpace(strings.TrimSuffix(line, "\r")) == poolUploadsOffLine {
			return true
		}
	}
	return false
}

func sitePoolName(siteID int) string { return fmt.Sprintf("site%d", siteID) }

// sitePoolFile is the pool of one site at one PHP version with the given
// values (nil: CelikPanel's held text, else the file's values, else defaults)
// and the site's own PHP settings (nil: the same order).
func sitePoolFile(request transport.SitePoolRequest, version string, values *poolValues, own *transport.SitePHPSettings, trigger string) ManagedSiteFile {
	poolName := sitePoolName(request.SiteID)
	path := poolFilePath(version, poolName)
	var content []byte
	if data, err := readManagedConfig(path); err == nil && len(data) <= maxManagedSiteFileBytes {
		content = data
	}
	choice := sitePoolChoose(path, content, request, version, values, own, defaultPoolValues())
	return ManagedSiteFile{
		Kind:                 transport.SiteFileKindPHPPool,
		Path:                 path,
		HeaderPrefix:         ManagedHeaderPrefixINI,
		Body:                 sitePoolBody(poolName, sitePoolIdentity(version, poolName, request.Username), choice.values, choice.uploadsOff, choice.block),
		Trigger:              trigger,
		RecordedSHA256:       request.RecordedSHA256,
		ExpectedFileSHA256:   request.ExpectedFileSHA256,
		ExpectedRenderSHA256: request.ExpectedRenderSHA256,
		Legacy:               legacyPoolRenders(version, poolName, request.Username, content),
		// After a put-back: php-fpm -t (validate) before any reload; the
		// reload only when PHP-FPM ran before (set12 cell RP1).
		ServiceActive: func() string { return phpFPMActive(version) },
	}
}

// sitePoolChoice is what a pool's text is made of besides its identity: the
// process-manager values, whether uploads are off, and the mail line with the
// site's own PHP settings block. The shared form's pool file and a site's own
// PHP service's configuration (site_php_service.go) take it from the same
// function, so their pool settings are the same text.
type sitePoolChoice struct {
	values     poolValues
	uploadsOff bool
	block      string
}

// sitePoolChoose decides the choice for the file at path whose current bytes
// are content: values == nil takes CelikPanel's held text, else the file's
// values, else defaults.
func sitePoolChoose(path string, content []byte, request transport.SitePoolRequest, version string, values *poolValues, own *transport.SitePHPSettings, defaults poolValues) sitePoolChoice {
	uploadsOff := poolUploadsOff(content)
	if held, ok := HeldPendingBody(path, ManagedHeaderPrefixINI); ok && values == nil {
		uploadsOff = poolUploadsOff([]byte(held))
	}
	switch request.Uploads {
	case transport.SitePoolUploadsOff:
		uploadsOff = true
	case transport.SitePoolUploadsOn:
		uploadsOff = false
	}
	chosen := defaults
	switch {
	case values != nil:
		chosen = *values
	default:
		if held, ok := HeldPendingBody(path, ManagedHeaderPrefixINI); ok {
			if parsed, found := poolValuesIn([]byte(held)); found {
				chosen = parsed.clamped()
				break
			}
		}
		if parsed, found := poolValuesIn(content); found {
			chosen = parsed.clamped()
		}
	}
	settings := sitePHPSettingsIn(content)
	if held, ok := HeldPendingBody(path, ManagedHeaderPrefixINI); ok {
		settings = sitePHPSettingsIn([]byte(held))
	}
	if own != nil {
		settings = *own
	}
	// A count the site chose above the plan's limit comes back when the
	// limit rises (a re-render: values == nil).
	if values == nil && settings.Processes > chosen.maxChildren {
		chosen.maxChildren = settings.Processes
		chosen = chosen.clamped()
	}
	// The pool's count is the site's own count; it is kept in the own
	// block when the plan's limit lowers pm.max_children below it.
	if settings.Processes < chosen.maxChildren {
		settings.Processes = chosen.maxChildren
	}
	chosen = chosen.withinProcesses(request.PHPLimits)
	block := sitePHPSettingsBlock(settings, request.PHPLimits, func() transport.SitePHPServerValues {
		server, _ := ReadPHPServerValues(version)
		return server
	}, chosen.maxChildren)
	// 23 Dec 2026: mail() answers false for a refused message
	// (site_php_mail.go); the same line in both forms.
	return sitePoolChoice{values: chosen, uploadsOff: uploadsOff, block: sitePHPMailBlock(version) + block}
}

func validateSitePoolRequest(request transport.SitePoolRequest) error {
	if request.SiteID < 1 {
		return fmt.Errorf("a positive site identity is required")
	}
	if err := ValidatePHPVersion(request.PHPVersion); err != nil {
		return err
	}
	switch request.Uploads {
	case transport.SitePoolUploadsKeep, transport.SitePoolUploadsOff, transport.SitePoolUploadsOn:
	default:
		return fmt.Errorf("unknown uploads state %q", request.Uploads)
	}
	switch request.PHPForm {
	case "", transport.SitePHPFormShared, transport.SitePHPFormPerSite:
	default:
		return fmt.Errorf("unknown PHP form %q", request.PHPForm)
	}
	return validatePoolIdentity("user", request.Username)
}

// InspectSitePool classifies a site's pool and computes the difference from
// CelikPanel's text. It writes nothing.
func (pm *PHPPoolManager) InspectSitePool(request transport.SitePoolRequest) (transport.SiteFileResult, string, bool, error) {
	if err := validateSitePoolRequest(request); err != nil {
		return transport.SiteFileResult{}, "", false, err
	}
	if request.PHPForm == transport.SitePHPFormPerSite {
		// R3-0: the site's own PHP service's configuration, classified by
		// its own header alone. This release has no text of its own for it
		// (it never writes it), so there is no difference to show.
		return inspectPerSitePHPConfig(request.SiteID), "", false, nil
	}
	managedConfigMutationMu.Lock()
	defer managedConfigMutationMu.Unlock()
	result, diff, truncated := InspectManagedSiteFile(sitePoolFile(request, request.PHPVersion, nil, nil, transport.SiteFileTriggerChange))
	return result, diff, truncated, nil
}

// inspectPerSitePHPConfig classifies site `siteID`'s own PHP service
// configuration as a pool file (R3-0). It reads only.
func inspectPerSitePHPConfig(siteID int) transport.SiteFileResult {
	path := PerSitePHPConfigPath(siteID)
	inspected := inspectSiteFileWith(path, ManagedHeaderPrefixINI, nil, "")
	return transport.SiteFileResult{
		Kind:       transport.SiteFileKindPHPPool,
		Path:       path,
		State:      inspected.state,
		Reason:     inspected.reason,
		Detail:     inspected.detail,
		FileSHA256: inspected.fileSHA,
	}
}

// perSitePHPRefused is the answer to every write asked of a site whose PHP
// runs in a service of its own (R3-0): nothing is written, neither the shared
// form's pool nor the site's own configuration.
func perSitePHPRefused(siteID int) transport.SiteFileResult {
	result := inspectPerSitePHPConfig(siteID)
	result.Outcome = transport.SiteFileOutcomeRefused
	result.Reason = transport.SiteFileReasonPerSitePHP
	result.Detail = "the site's PHP runs in " + PerSitePHPUnit(siteID) + ", which this release does not change"
	return result
}

// ApplySitePool is every write of a site's pool: a save of the pool page's
// values, a PHP version switch, and the site configuration page's take,
// recreate and apply. The file is classified first; only the render rule's
// writes happen (ApplyManagedSiteFile).
func (pm *PHPPoolManager) ApplySitePool(request transport.SitePoolRequest) (transport.SiteFileResult, error) {
	if err := validateSitePoolRequest(request); err != nil {
		return transport.SiteFileResult{}, err
	}
	if refused, ok := perSitePHPWriteRefused(request); ok {
		return refused, nil
	}
	managedConfigMutationMu.Lock()
	defer managedConfigMutationMu.Unlock()
	return applySitePoolLocked(request)
}

// perSitePHPWriteRefused answers a write asked for a site whose record names
// its own PHP service (R3-0): refused, nothing written.
func perSitePHPWriteRefused(request transport.SitePoolRequest) (transport.SiteFileResult, bool) {
	if request.PHPForm != transport.SitePHPFormPerSite {
		return transport.SiteFileResult{}, false
	}
	return perSitePHPRefused(request.SiteID), true
}

func phpValidate(version string) func() error {
	return func() error { return phpFPMConfigTest(version) }
}

func phpReload(version string) func() error {
	return func() error { return reloadPHPFPM(version) }
}

func applySitePoolLocked(request transport.SitePoolRequest) (transport.SiteFileResult, error) {
	version := request.PHPVersion
	if request.Operation == transport.SitePoolOperationSwitch {
		return switchSitePoolLocked(request)
	}
	file, err := sitePoolFileForOperation(request, sitePoolFile)
	if err != nil {
		return transport.SiteFileResult{}, err
	}
	return ApplyManagedSiteFile(file, phpValidate(version), phpReload(version))
}

// sitePoolFileFunc renders one site's pool text for an operation: the shared
// form's pool file (sitePoolFile) or a site's own PHP service's configuration
// (perSitePHPConfigFile). values and own nil: as the file holds them.
type sitePoolFileFunc func(request transport.SitePoolRequest, version string, values *poolValues, own *transport.SitePHPSettings, trigger string) ManagedSiteFile

// sitePoolFileForOperation is the file an operation other than a switch
// writes, the same for both forms (R3a: one function decides the values, so a
// site's own PHP service takes exactly the shared form's settings).
func sitePoolFileForOperation(request transport.SitePoolRequest, render sitePoolFileFunc) (ManagedSiteFile, error) {
	version := request.PHPVersion
	switch request.Operation {
	case transport.SitePoolOperationSave:
		if request.Values == nil {
			return ManagedSiteFile{}, fmt.Errorf("a pool save needs its values")
		}
		current := render(request, version, nil, nil, transport.SiteFileTriggerChange)
		fallback, _ := poolValuesIn([]byte(current.Body))
		values := poolValuesFromRequest(*request.Values, fallback)
		// The pool page's explicit count replaces a kept own count.
		own := sitePHPSettingsIn([]byte(current.Body))
		own.Processes = 0
		return render(request, version, &values, &own, transport.SiteFileTriggerChange), nil
	case transport.SitePoolOperationSettings:
		// alpha.128: the site's own PHP values; the pool's other values are
		// kept, its process count only changes when one is sent.
		if err := ValidateSitePHPSettings(request.PHPSettings); err != nil {
			return ManagedSiteFile{}, err
		}
		current := render(request, version, nil, nil, transport.SiteFileTriggerChange)
		values, found := poolValuesIn([]byte(current.Body))
		if !found {
			values = defaultPoolValues()
		}
		own := request.PHPSettings
		if request.PHPSettings.Processes > 0 {
			values.maxChildren = request.PHPSettings.Processes
		} else {
			// No count sent: a count kept above the limit stays.
			own.Processes = sitePHPSettingsIn([]byte(current.Body)).Processes
			if own.Processes > values.maxChildren {
				values.maxChildren = own.Processes
			}
		}
		values = values.clamped().withinProcesses(request.PHPLimits)
		return render(request, version, &values, &own, transport.SiteFileTriggerChange), nil
	case transport.SitePoolOperationTake:
		return render(request, version, nil, nil, transport.SiteFileTriggerTake), nil
	case transport.SitePoolOperationRecreate:
		return render(request, version, nil, nil, transport.SiteFileTriggerRecreate), nil
	case transport.SitePoolOperationApply:
		return render(request, version, nil, nil, transport.SiteFileTriggerChange), nil
	case transport.SitePoolOperationCreate:
		return render(request, version, nil, nil, transport.SiteFileTriggerCreate), nil
	}
	return ManagedSiteFile{}, fmt.Errorf("unknown pool operation %q", request.Operation)
}

// switchSitePoolLocked moves a site's pool to another PHP version. The source
// file must be CelikPanel's unchanged text (or an adopted earlier text): any
// other source is kept with CelikPanel's text held beside it and nothing is
// written. The target is written only where no file is; then the source is
// removed. A failure on either side puts both back.
func switchSitePoolLocked(request transport.SitePoolRequest) (transport.SiteFileResult, error) {
	oldVersion, newVersion := request.PHPVersion, request.NewPHPVersion
	if err := ValidatePHPVersion(newVersion); err != nil {
		return transport.SiteFileResult{}, err
	}
	if oldVersion == newVersion {
		return transport.SiteFileResult{}, fmt.Errorf("source and target PHP versions are identical")
	}
	source := sitePoolFile(request, oldVersion, nil, nil, transport.SiteFileTriggerChange)
	sourceInspected := source.inspect()
	if sourceInspected.state != transport.SiteFileManagedUnchanged {
		// Kept, missing or refused: the rule writes nothing here; a kept file
		// gets CelikPanel's text beside it.
		return ApplyManagedSiteFile(source, nil, nil)
	}
	values, found := poolValuesIn(sourceInspected.content)
	if !found {
		values = defaultPoolValues()
	}
	values = values.clamped()
	targetRequest := request
	if targetRequest.Uploads == transport.SitePoolUploadsKeep {
		targetRequest.Uploads = transport.SitePoolUploadsFor(poolUploadsOff(sourceInspected.content))
	}
	targetRequest.PHPVersion = newVersion
	targetRequest.RecordedSHA256 = ""
	// alpha.128: the site's own PHP values move with it.
	own := sitePHPSettingsIn(sourceInspected.content)
	target := sitePoolFile(targetRequest, newVersion, &values, &own, transport.SiteFileTriggerCreate)
	targetInspected := target.inspect()
	if targetInspected.state != transport.SiteFileAbsent {
		result := target.result(targetInspected)
		result.Outcome = transport.SiteFileOutcomeRefused
		result.Reason = transport.SiteFileReasonNotApplicable
		return result, nil
	}
	result, err := ApplyManagedSiteFile(target, phpValidate(newVersion), phpReload(newVersion))
	if err != nil || !SiteFileApplied(result.Outcome) {
		return result, err
	}
	result.AdoptedFrom = sourceInspected.adoptedFrom
	// S4 R1 fix round: the last site leaving a version whose stock pool
	// CelikPanel turned off puts that pool back first (stock_pool_keep.go).
	undoKeep, removeErr := KeepAPoolBeside(source.Path)
	if removeErr == nil {
		removeErr = removeInspectedSiteFile(source.Path, sourceInspected)
	}
	// sourceRestoreErr: the source pool was removed, its version's PHP-FPM
	// did not take that, and putting it back (or reloading after) failed.
	var sourceRestoreErr error
	if removeErr != nil && undoKeep != nil {
		// Nothing was removed: the stock pool goes off again.
		removeErr = errors.Join(removeErr, undoKeep())
		undoKeep = nil
	}
	if removeErr == nil {
		removeErr = phpFPMConfigTest(oldVersion)
		if removeErr == nil {
			// A stopped source version (a security emergency, D-043) has
			// nothing to reload; it reads its pools when it next starts.
			removeErr = reloadPHPFPMIfRunning(oldVersion)
		}
		if removeErr != nil {
			var keepErr error
			if undoKeep != nil {
				keepErr = undoKeep()
			}
			sourceRestoreErr = errors.Join(restoreManagedSiteFile(source.Path, sourceInspected), keepErr, reloadPHPFPMIfRunning(oldVersion))
			removeErr = errors.Join(removeErr, sourceRestoreErr)
		}
	}
	if removeErr != nil {
		cleanup := errors.Join(os.Remove(target.Path), reloadPHPFPM(newVersion))
		result.Outcome = transport.SiteFileOutcomeFailed
		result.Reason = transport.SiteFileReasonReloadFailed
		result.Detail = boundedSiteFileDetail("remove the PHP " + oldVersion + " pool: " + removeErr.Error())
		if cleanup != nil || sourceRestoreErr != nil {
			result.Restore = transport.SiteFileRestoreUnconfirmed
			return result, fmt.Errorf("remove source PHP %s pool: %w; rollback incomplete: rollback target pool: %v", oldVersion, removeErr, cleanup)
		}
		result.Restore = transport.SiteFileRestoreConfirmed
		return result, nil
	}
	removeStalePending(source.Path)
	return result, nil
}

// removeInspectedSiteFile removes the file only when it is still the bytes
// that were classified.
func removeInspectedSiteFile(path string, inspected siteFileInspection) error {
	current, err := readManagedConfig(path)
	if err != nil {
		return err
	}
	if sha256Hex(current) != inspected.fileSHA {
		return errSiteFileChanged
	}
	return removeManagedConfigFile(path)
}

// siteFileHeld turns a result the rule did not apply into an error for the
// pool RPCs that answer only with an error.
func siteFileHeld(result transport.SiteFileResult, err error) error {
	if err != nil {
		return err
	}
	if SiteFileApplied(result.Outcome) {
		return nil
	}
	if result.Outcome == transport.SiteFileOutcomeFailed {
		switch result.Service {
		case transport.SiteFileServiceNotReloaded:
			return fmt.Errorf("%s: %s; previous configuration restored, PHP-FPM not reloaded (%s): %s",
				result.Reason, result.Detail, result.ServiceReason, result.ServiceCheck)
		case transport.SiteFileServiceNotRunning:
			return fmt.Errorf("%s: %s; previous configuration restored, PHP-FPM was not running and was not started", result.Reason, result.Detail)
		}
		return fmt.Errorf("%s: %s; previous configuration restored and activated", result.Reason, result.Detail)
	}
	return &SiteFileHeldError{File: result}
}
