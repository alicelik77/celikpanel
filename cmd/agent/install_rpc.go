package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/transport"
)

// One-click service installation — the flip side of "what isn't installed is
// invisible": nothing is preinstalled, and the admin adds exactly the
// services they want. The service ID is validated against the fixed
// catalogue, so only known packages are ever installed; the distro family
// decides the real package names.
//
// Tek tıkla servis kurulumu — "kurulu olmayan görünmez"in öteki yüzü: hiçbir
// şey önceden kurulmaz ve yönetici tam istediği servisleri ekler. Servis
// ID'si sabit kataloğa karşı doğrulanır; böylece yalnız bilinen paketler
// kurulur; gerçek paket adlarına dağıtım ailesi karar verir.

type InstallServiceRequest = transport.InstallServiceRequest

type InstallServiceResponse = transport.InstallServiceResponse

const genericDNSEngineWorkflowRequired = "BIND and PowerDNS must be installed, activated, switched, removed, or controlled through the dedicated DNS infrastructure workflow"

func genericDNSEngineMutationRefusal(service *core.ManagedService) string {
	if service != nil && service.ConflictGroup == "dns-server" {
		return genericDNSEngineWorkflowRequired
	}
	return ""
}

// validateRepoPackageSelection accepts a caller-selected package only when the
// service catalogue explicitly declares a non-empty PackagePattern and that
// pattern matches the entire package name. This validation is intentionally
// pure so it runs before any package-manager probe.
//
// validateRepoPackageSelection, çağıranın seçtiği paketi yalnızca servis
// kataloğu boş olmayan bir PackagePattern tanımlıyorsa ve desen paket adının
// tamamıyla eşleşiyorsa kabul eder. Bu doğrulama bilerek saftır; paket
// yöneticisine herhangi bir sorgu yapılmadan önce çalışır.
func validateRepoPackageSelection(svc *core.ManagedService, packageName string) ([]string, error) {
	if svc == nil || svc.Repo == nil {
		return nil, fmt.Errorf("this service does not offer version selection")
	}
	pattern := strings.TrimSpace(svc.Repo.PackagePattern)
	if pattern == "" {
		return nil, fmt.Errorf("this service does not offer version selection")
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid package pattern in catalogue")
	}
	match := re.FindStringSubmatch(packageName)
	if match == nil || match[0] != packageName {
		return nil, fmt.Errorf("%q is not a valid version package for %s", packageName, svc.Name)
	}
	return match, nil
}

// InstallService installs a managed service by its catalog ID, then enables +
// starts its systemd unit so it is actually running (and survives reboot)
// right after. Already-present services take the same idempotent preparation,
// configuration and readiness path so a partial install can be repaired.
// InstallService, katalog kimliğiyle yönetilen bir servisi kurar, sonra
// systemd unit'ini etkinleştirip başlatır; böylece hemen ardından gerçekten
// çalışır (ve reboot'tan sağ çıkar). Zaten kurulu servisler dürüstçe
// bildirilen bir no-op'tur.
func (a *Agent) InstallService(req *InstallServiceRequest, resp *InstallServiceResponse) error {
	*resp = InstallServiceResponse{}
	if req == nil {
		resp.Error = "missing request"
		return nil
	}
	serviceID := req.ID
	packageName := req.Package
	svc := core.GetManagedServiceByID(serviceID)
	// The database tool's entry (design §F; in the catalogue's list since
	// slice S3) takes no package, version or PHP choice.
	if serviceID == core.DBManagerServiceID {
		svc = &core.DBManagerComponent
		if refusal := carriedSelectionRefusal(req); refusal != "" {
			resp.Error = refusal
			return nil
		}
	}
	if svc == nil {
		resp.Error = "unknown service"
		return nil
	}
	if refusal := genericDNSEngineMutationRefusal(svc); refusal != "" {
		resp.Error = refusal
		return nil
	}

	// Reject an arbitrary or non-versioned package before detectPkgFamily or
	// packageInstalled can invoke a package-manager command.
	// Keyfi ya da sürümlü olmayan paketi detectPkgFamily veya packageInstalled
	// bir paket-yöneticisi komutu çalıştırmadan önce reddet.
	var selectedPackageMatch []string
	if packageName != "" {
		var err error
		selectedPackageMatch, err = validateRepoPackageSelection(svc, packageName)
		if err != nil {
			resp.Error = err.Error()
			return nil
		}
	}

	// A PHP version is chosen only for a database tool (alpha.105).
	phpTool := phpToolForInstall(svc.ID)
	phpVersion := strings.TrimSpace(req.PHPVersion)
	if phpVersion != "" && (phpTool == "" || !phpVersionText.MatchString(phpVersion)) {
		resp.Error = "a PHP version is chosen only for phpMyAdmin and phpPgAdmin"
		return nil
	}

	authorizedReq := *req
	authorizedReq.ID = svc.ID
	authorizedReq.Package = packageName
	req = &authorizedReq
	ctx, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepInstallService, svc.ID, packageName, "install"),
	)
	if err != nil {
		*resp = InstallServiceResponse{Error: err.Error()}
		return nil
	}
	defer finishStep()
	if svc.Carried() {
		r := dbManagerSys.Install(ctx)
		resp.Installed, resp.Detail = r.OK, dbManagerOutcomeText(r)
		if !r.OK {
			// The code travels as a code (transport.DBManagerCode), never
			// only inside the text (fix round 1, B8).
			resp.Error, resp.ErrorCode = resp.Detail, r.Code
		}
		return nil
	}
	return a.installServiceWith(ctx, req, svc, selectedPackageMatch, phpTool, phpVersion, resp)
}

// firstPHPToolInstall: the tool was not on the host before this install and
// is now. Only then may its proof move it to another PHP version; a tool
// already installed (a repair, a second install) is never moved
// (alpha.104 rule).
func firstPHPToolInstall(tool string, before bool) bool {
	return tool != "" && !before && phpToolInstalledCheck(tool)
}

// installServiceWith is InstallService's work under its held mutation step
// (alpha.105: the disposable-VM evidence calls it directly).
// installServiceWith, InstallService'in tutulan adım altındaki işidir.
func (a *Agent) installServiceWith(ctx context.Context, req *InstallServiceRequest, svc *core.ManagedService, selectedPackageMatch []string, phpTool, phpVersion string, resp *InstallServiceResponse) error {
	profile, err := detectHostPlatform()
	if err != nil {
		resp.Error = fmt.Sprintf("detect host platform: %v", err)
		return nil
	}
	family := string(profile.PackageManager)
	systemctl, err := executableForProfile(profile, family, "systemctl")
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	if reason := core.ManagedServiceInstallDisabledReason(svc, family); reason != "" {
		resp.Error = reason
		return nil
	}

	// A version pick is validated before anything else, because it changes what
	// "already installed" even means.
	// Sürüm seçimi her şeyden önce doğrulanır, çünkü "zaten kurulu"nun ne
	// demek olduğunu değiştiren şey odur.
	var versionPrefix string
	if req.Package != "" {
		// Version selection comes from a managed vendor repo, which is apt-only
		// today. Without this the pick sails through validation and dies inside
		// pacman as "target not found: php8.3-fpm" — a package-manager error
		// shown to someone who asked the panel a product question.
		// Sürüm seçimi yönetilen bir vendor deposundan gelir ve bugün yalnız
		// apt'te vardır. Bu olmadan seçim doğrulamayı geçip pacman'in içinde
		// "target not found: php8.3-fpm" diye ölür — panele ürün sorusu soran
		// birine gösterilen bir paket-yöneticisi hatası.
		if family != "apt" {
			resp.Error = "choosing a version needs a managed repository, which currently requires a verified APT package ecosystem"
			return nil
		}
		if len(selectedPackageMatch) > 1 {
			versionPrefix = selectedPackageMatch[1]
		}
	}

	// For a plain install the question is "is this service here?"; for a version
	// pick it is "is THIS VERSION here?". Asking the first question for both is
	// what made a second PHP impossible: with 8.4 present, a request for 8.3 was
	// answered "PHP-FPM is already installed" and refused — the admin could not
	// give a customer the version they needed even with Sury enabled, which is
	// the whole point of D-014's chain.
	// Düz kurulumda soru "bu servis burada mı?"dır; sürüm seçiminde "BU SÜRÜM
	// burada mı?". İkisi için de ilk soruyu sormak, ikinci bir PHP'yi imkânsız
	// kılan şeydi: 8.4 varken 8.3 isteği "PHP-FPM zaten kurulu" diye
	// reddediliyordu — Sury açık olsa bile admin, müşterinin ihtiyacı olan
	// sürümü veremiyordu; D-014'ün zincirinin tüm amacı buydu.
	alreadyPresent := a.serviceInstalledWithProfile(svc, profile)
	if req.Package != "" {
		alreadyPresent = packageInstalledForProfile(profile, req.Package)
	}

	// Requirements first: a dependent tool without its parent service would
	// install broken (phpMyAdmin with no MariaDB, no web server, no PHP). The
	// UI blocks this too; the agent is the enforcement that cannot be skipped.
	// Önce gereksinimler: üst servisi olmayan bağımlı araç bozuk kurulur
	// (MariaDB'siz, web sunucususuz, PHP'siz phpMyAdmin). UI da engeller;
	// atlatılamayan uygulayıcı agent'tır.
	installed := a.installedServiceSetWithProfile(profile)
	if missing := core.RequirementsMissing(svc, installed); len(missing) > 0 {
		resp.Error = fmt.Sprintf("%s requires %s — install that first from Components",
			svc.Name, strings.Join(missing, ", "))
		return nil
	}

	// The seat, enforced HERE and not only in the browser. Two members of a
	// seat bind the same port, so the second one installs and immediately dies
	// — proven live on Boston: with Redis holding 6379, a panel call installed
	// valkey-server and systemd gave up after five failed starts. The row said
	// "conflicts with Redis"; the API did it anyway.
	// Koltuk, yalnız tarayıcıda değil BURADA uygulanır. Bir koltuğun iki üyesi
	// aynı portu tutar; ikincisi kurulur ve anında ölür — Boston'da canlı
	// kanıtlandı: Redis 6379'u tutarken bir panel çağrısı valkey-server kurdu ve
	// systemd beş başarısız başlatmadan sonra pes etti. Satır "Redis ile
	// çakışıyor" diyordu; API yine de yaptı.
	if taken := core.SeatTakenBy(svc, installed); taken != "" {
		resp.Error = fmt.Sprintf("%s cannot run alongside %s — they do the same job and would fight over the same port. Remove %s first.",
			svc.Name, taken, taken)
		return nil
	}

	// D-055 slice S2, fix round 1 (S1): Exim is never installed over what an
	// earlier Exim left (a package in any state, /etc/exim4, an exim4 unit of
	// any kind); the refusal comes before anything is held or installed.
	if svc.ID == eximServiceID && family == "apt" {
		if refusal := refuseInstallOverEarlierExim(ctx, svc, profile, systemctl); refusal != "" {
			resp.Error, resp.ErrorCode = refusal, errCodeInstallEarlierExim
			return nil
		}
	}

	// Native cron is installed only where the host has none. Any existing
	// cron is the owner's: no package, unit or configuration change (D-022).
	// Yerel cron yalnız sunucuda hiç yokken kurulur. Var olan her cron
	// sahibinindir: paket, unit ya da yapılandırma değişmez (D-022).
	if svc.ID == core.NativeCronServiceID && nativeCronPresent(alreadyPresent, hostNativeCronProbe(systemctl)) {
		resp.PreservedExisting = true
		resp.Detail = "an existing cron service was found and left unchanged"
		return nil
	}

	pkgs := svc.Packages[family]
	if len(pkgs) == 0 {
		resp.Error = fmt.Sprintf("%s cannot be installed automatically on this system yet", svc.Name)
		return nil
	}

	// A version pick from the service's managed repo replaces the distro
	// default — but only if the service actually has a repo and the requested
	// name matches its pattern, so this can never install an arbitrary package.
	// Servisin yönetilen deposundan bir sürüm seçimi dağıtım varsayılanının
	// yerini alır — ama yalnız servisin gerçekten bir deposu varsa ve istenen ad
	// desenine uyuyorsa; böylece bu asla keyfi bir paket kuramaz.
	var skipped []string
	// alpha.107 (D-038 §1/§7): with the component's vendor repository
	// enabled, the exact version the distribution's default package brings
	// is installed in its place, never the moving default package.
	effectivePackage := req.Package
	if req.Package == "" && family == "apt" && svc.Repo != nil {
		aptCache, err := executableForProfile(profile, family, "apt-cache")
		if err != nil {
			resp.Error = err.Error()
			return nil
		}
		exact, err := exactDefaultPackage(ctx, svc, family, hostExactDefaultOps(aptCache))
		if err != nil {
			resp.Error = err.Error()
			return nil
		}
		if exact != "" {
			pkgs = []string{exact}
			effectivePackage = exact
		}
	}
	// Beta-1 lab (17 Dec 2026): PHP-FPM installed without a picked version
	// (the first setup, or the default from Components) on a server with no
	// PHP yet brings the distribution's own version's companions, the
	// database drivers among them, as a picked version does.
	// Sürümü seçilmeden kurulan PHP de eşlik eden paketleri getirir.
	if req.Package == "" && family == "apt" && svc.ID == "php-fpm" {
		aptCache, err := executableForProfile(profile, family, "apt-cache")
		if err != nil {
			resp.Error = err.Error()
			return nil
		}
		offered, notOffered := defaultVersionCompanions(svc, profile.ID, profile.Version, alreadyPresent, phpVersionPresent, func(name string) bool {
			return packageAvailableWithExecutable(name, aptCache)
		})
		pkgs = append(append([]string{}, pkgs...), offered...)
		skipped = notOffered
	}
	if req.Package != "" {
		pkgs = []string{req.Package}

		// A picked version installs bare without its companions — `php8.3-fpm`
		// alone has no database driver, mbstring or curl, so the panel would
		// report success for a runtime that cannot serve WordPress or Laravel.
		// Companions are filtered to what apt actually offers for THIS version
		// and the rest is reported: Sury publishes no php8.5-opcache, and a
		// strict install would refuse PHP 8.5 entirely over one extension.
		// Seçilen bir sürüm companion'ları olmadan çıplak kurulur — tek başına
		// `php8.3-fpm`in veritabanı sürücüsü, mbstring'i, curl'ü yoktur; panel,
		// WordPress ya da Laravel sunamayacak bir runtime için başarı
		// bildirirdi. Companion'lar apt'ın BU sürüm için gerçekten sunduklarına
		// süzülür, kalanı raporlanır: Sury php8.5-opcache yayınlamıyor ve katı
		// bir kurulum tek bir uzantı yüzünden PHP 8.5'i tümüyle reddederdi.
		if versionPrefix != "" && len(svc.Repo.VersionCompanions) > 0 {
			aptCache, err := executableForProfile(profile, family, "apt-cache")
			if err != nil {
				resp.Error = err.Error()
				return nil
			}
			offered, notOffered := versionCompanionPackages(svc, versionPrefix, func(name string) bool {
				return packageAvailableWithExecutable(name, aptCache)
			})
			pkgs = append(pkgs, offered...)
			skipped = notOffered
		}
		// alpha.107: a version only the vendor ships (no distribution
		// candidate) takes the vendor's shared packages it needs, named
		// exactly (php-common=…, libpq5=…) and confirmed by the owner.
		if family == "apt" {
			pkgs = append(pkgs, hostVendorSharedPackageArgs(svc.Repo, req.Package)...)
		}
	}

	// A database tool installed for a chosen PHP version (alpha.105, a
	// bundle's choice) brings its extension packages for that version; a
	// version that cannot serve the tool is refused before anything
	// changes, with the reason.
	toolBefore := phpTool != "" && phpToolInstalledCheck(phpTool)
	if phpVersion != "" {
		refuse := func(refusal *transport.InstallPreviewRefusal) {
			resp.ErrorCode = errCodeInstallPHPVersionRefused
			switch refusal.Code {
			case "php_extensions_unavailable":
				resp.Error = fmt.Sprintf("%s cannot run on PHP %s here: %s has no installation candidate; choose another PHP version. Nothing was installed",
					svc.Name, phpVersion, strings.Join(refusal.Packages, ", "))
			case "php_version_unsupported":
				resp.Error = "choosing a PHP version for a tool is available on Debian and Ubuntu; this system runs one PHP. Nothing was installed"
			default:
				resp.Error = fmt.Sprintf("PHP %s is not installed; install PHP-FPM %s first, or choose another PHP version. Nothing was installed", phpVersion, phpVersion)
			}
		}
		if family != "apt" {
			refuse(&transport.InstallPreviewRefusal{Code: "php_version_unsupported"})
			return nil
		}
		if !phpVersionInstalled(phpVersion) {
			refuse(&transport.InstallPreviewRefusal{Code: "php_version_unavailable"})
			return nil
		}
		aptCache, err := executableForProfile(profile, family, "apt-cache")
		if err != nil {
			resp.Error = err.Error()
			return nil
		}
		extensions, refusal := phpToolVersionPackages(phpTool, phpVersion, family,
			func(name string) bool { return packageInstalledForProfile(profile, name) },
			func(name string) bool { return packageAvailableWithExecutable(name, aptCache) },
			nil)
		if refusal != nil {
			refuse(refusal)
			return nil
		}
		pkgs = append(pkgs, extensions...)
	}
	// alpha.118: the web server's traffic logs are rotated by the operating
	// system's logrotate; minimal Debian 13 and Arch images lack it. The
	// official package comes with nginx (named, so the owner's install check
	// shows it) and stays when nginx is removed: it is a base system tool.
	pkgs = withLogrotateCompanion(svc.ID, pkgs, trafficLogrotatePresent())
	// 23 Dec 2026: ClamAV and Postfix together bring the bridge between them,
	// whichever of the two comes second (mail_virus_clamav.go).
	pkgs = withMailVirusCompanion(svc.ID, family, pkgs, installed["postfix"], installed["clamav"])
	requiresRepo, err := core.InstallRequiresManagedRepository(svc, req.Package)
	if err != nil {
		resp.Error = fmt.Sprintf("repository policy failed: %v", err)
		return nil
	}
	// alpha.108: a PostgreSQL major the distribution itself ships
	// (postgresql-17 on Debian 13) is installed by its exact name without
	// the vendor repository; only a major the distribution does not ship
	// needs PGDG.
	if requiresRepo && family == "apt" && svc.ID == "postgresql" && req.Package != "" && !svc.Repo.Required && pgDistributionOffers(req.Package) {
		requiresRepo = false
	}
	// alpha.118 (lab): the PHP version the distribution itself ships
	// (php8.4-fpm on Debian 13) installs from the distribution's archive with
	// its extension packages; no vendor repository is needed.
	if requiresRepo && family == "apt" && !svc.Repo.Required &&
		core.DistributionShipsSelectedPackage(svc, profile.ID, profile.Version, req.Package) {
		requiresRepo = false
	}
	if family == "apt" && requiresRepo {
		var repoStatus RepoStatusResponse
		if err := a.RepoStatus(&EnableRepoRequest{RepoID: svc.Repo.ID}, &repoStatus); err != nil {
			resp.Error = fmt.Sprintf("required repository status failed: %v", err)
			return nil
		}
		if repoStatus.Error != "" || !repoStatus.Enabled {
			if req.Package != "" {
				resp.Error = fmt.Sprintf("selected package %s requires the %s repository; enable it from Components first", req.Package, svc.Repo.Name)
			} else {
				resp.Error = fmt.Sprintf("%s requires the %s repository; enable it from Components first", svc.Name, svc.Repo.Name)
			}
			return nil
		}
	}

	// D-055 (A1a, review 2 M1 and M3): before apt, dpkg's own three words
	// for apache2 decide. Truly absent: CelikPanel's install record is begun
	// (it replaces an earlier one) and completed after the package install
	// with the identity of this installation; readiness changes Apache only
	// with it, or where CelikPanel's own readiness is there
	// (apache_ready_authority.go). Installed with any want word (a hold
	// included): the package is there, not missing for this job, and no
	// record is written. Any other state: refused here, nothing installed or
	// recorded.
	//
	// Fix round 4 (review 3A, M2): when the package was there before this
	// job, readiness's authority is asked here, by reads only, before
	// anything else this job would do for Apache; a refusal ends the job with
	// that coded refusal, and nothing is installed, enabled, started or
	// recorded. Where it holds, the unit is left as found below.
	apacheRecordBegun, apacheInstalled := false, false
	if svc.ID == webServerApache && family == "apt" {
		var err error
		apacheRecordBegun, apacheInstalled, err = apacheInstallStepBefore(ctx, defaultApacheReadyEnv(), apacheHostRunner, req.MutationRequestID)
		if err != nil {
			apacheInstallRefused(err, resp)
			return nil
		}
	}

	// An unfinished guarded install of this service is continued: its units
	// are still masked and its preparation runs again as a fresh install.
	var startGuard *packageStartGuard
	if packageStartGuardApplies(req.ID, family) {
		resumed, err := resumePackageStartGuard(defaultPackageStartGuardOps(systemctl), req.ID)
		if err != nil {
			resp.Error = err.Error()
			return nil
		}
		startGuard = resumed
	}

	missingPackages := make([]string, 0, len(pkgs))
	for _, pkg := range pkgs {
		if pkg == "apache2" && apacheInstalled {
			continue
		}
		if !packageInstalledForProfile(profile, pkg) {
			missingPackages = append(missingPackages, pkg)
		}
	}
	if len(missingPackages) > 0 {
		// alpha.105: what the simulation would install beyond what this
		// install names is judged right before the real install; a notable
		// package the owner did not confirm refuses it.
		var guard func(aptSimulation) error
		if req.CheckInstalls {
			classification := newInstallClassification(family, missingPackages, []string{svc.ID}, []string{phpVersion}, installed)
			if family == "apt" {
				classification.vendorOf = hostVendorVersionLookup()
			}
			guard = notableInstallGuardAccepting(classification, missingPackages, req.ConfirmedInstalls, req.AcceptedPointUpdates)
		}
		installMissingPackages := func() (string, error) {
			return installPackagesGuardedContext(ctx, family, missingPackages, strings.TrimSpace(req.Package), guard)
		}
		var installErr error
		if serviceUsesBINDPackageInstallGuard(req.ID) {
			_, installErr = installBINDPackagesWithGuard(ctx, systemctl, installMissingPackages)
		} else if packageStartGuardApplies(req.ID, family) {
			if startGuard == nil {
				guard, err := beginPackageStartGuard(ctx, defaultPackageStartGuardOps(systemctl), req.ID)
				if err != nil {
					resp.Error = fmt.Sprintf("%s could not be held stopped for its package install, so nothing was installed: %v", svc.Name, err)
					return nil
				}
				startGuard = guard
			}
			_, installErr = installMissingPackages()
			if installErr != nil {
				// A failed package transaction leaves the host as before.
				if releaseErr := startGuard.releaseAfterFailure(ctx); releaseErr != nil {
					installErr = errors.Join(installErr, fmt.Errorf("release the package start guard: %w; %s", releaseErr, startGuard.heldNotice()))
				}
			}
		} else {
			_, installErr = installMissingPackages()
		}
		if installErr != nil {
			var notable *packageInstallNotableRefusal
			var vendor *packageInstallVendorRefusal
			var modPHP *packageInstallModPHPRefusal
			if errors.As(installErr, &modPHP) {
				resp.ErrorCode = errCodeInstallModPHPRefused
			} else if errors.As(installErr, &notable) {
				resp.ErrorCode = errCodeInstallNeedsConfirmation
				resp.Notable = append([]transport.NotableInstall{}, notable.Notable...)
			} else if errors.As(installErr, &vendor) {
				resp.ErrorCode = errCodeInstallVendorReplacement
				resp.Notable = append([]transport.NotableInstall{}, vendor.Notable...)
			}
			resp.Error = fmt.Sprintf("package install failed: %v", installErr)
			// Fix round 4 (review 3A, S2): a failed install that left
			// apache2 absent leaves no begun record behind.
			if apacheRecordBegun {
				if note := apacheAfterFailedInstall(ctx, apacheHostRunner); note != "" {
					resp.Error += "; " + note
				}
			}
			return nil
		}
		// alpha.107: what is now installed from the vendor repository
		// keeps following it; everything else stays with the distribution.
		if family == "apt" && svc.Repo != nil {
			refreshRepoConfinement(svc.Repo)
		}
	}
	if apacheRecordBegun {
		if err := completeApacheInstallStep(ctx, apacheHostRunner); err != nil {
			resp.Error = err.Error()
			return nil
		}
	}
	// A tool installed for the first time for a chosen PHP version is bound
	// to it before its configuration is written (alpha.105).
	if firstPHPToolInstall(phpTool, toolBefore) {
		resp.FirstInstall = true
		if phpVersion != "" {
			if err := writePHPToolBinding(phpTool, phpVersion); err != nil {
				resp.Error = fmt.Sprintf("record %s PHP version: %v", svc.Name, err)
				return nil
			}
		}
	}
	if err := prepareInstalledServiceContext(ctx, req.ID, family); err != nil {
		resp.Error = fmt.Sprintf("service preparation failed: %v", err)
		return nil
	}
	// alpha.117: vsftpd gets CelikPanel's TLS-only configuration before the
	// firewall opens port 21. A vsftpd the owner installed earlier keeps the
	// owner's configuration.
	if req.ID == "vsftpd" {
		fresh := len(missingPackages) > 0 || startGuard.wasResumed()
		if err := prepareInstalledVsftpd(ctx, fresh, startGuard.held()); err != nil {
			resp.Error = fmt.Sprintf("FTP preparation failed: %v", err)
			if notice := startGuard.heldNotice(); notice != "" {
				resp.Error += "; " + notice
			}
			return nil
		}
	}
	// D-055 slice S2: Exim runs with the configuration its package wrote. It is
	// checked while its unit is still held: the chooser must now read Exim as
	// this server's SMTP server and Exim must accept that configuration. A
	// refusal keeps the unit held, so nothing serves until the install is
	// repeated.
	if req.ID == eximServiceID && family == "apt" {
		reading, readErr := a.smtpServerOnHost(profile)
		if err := a.prepareInstalledExim(ctx, reading, readErr); err != nil {
			resp.Error = fmt.Sprintf("Exim was installed but is not started: %v", err)
			if notice := startGuard.heldNotice(); notice != "" {
				resp.Error += "; " + notice
			}
			return nil
		}
	}
	// CelikPanel's configuration is in place: the units the package brought
	// are unmasked, still stopped; they start below with that configuration
	// (Postfix and Dovecot only after the mail stack configuration).
	if err := startGuard.release(ctx); err != nil {
		resp.Error = fmt.Sprintf("%s was installed but its units could not be released: %v; %s", svc.Name, err, startGuard.heldNotice())
		return nil
	}

	// After a version pick, enable the unit that version actually brought —
	// firstPresentUnit returns the NEWEST present unit, which after installing
	// 8.3 next to an existing 8.4 would start 8.4 and leave the version the
	// operator just asked for stopped.
	// Sürüm seçiminden sonra, o sürümün gerçekten getirdiği unit etkinleştirilir
	// — firstPresentUnit mevcut EN YENİ unit'i döndürür; var olan 8.4'ün yanına
	// 8.3 kurulduktan sonra bu, 8.4'ü başlatıp operatörün az önce istediği
	// sürümü durmuş bırakırdı.
	// alpha.108 (real-system finding): a PGDG major on the distribution's
	// postgresql-common may come without its cluster; it is created on the
	// first free port before its unit is started.
	if svc.ID == "postgresql" && family == "apt" && pgVersionPackageRe.MatchString(effectivePackage) {
		if _, _, err := pgEnsureMainCluster(ctx, pgClusterHostActive(), effectivePackage, pgCreateMainCluster); err != nil {
			resp.Error = fmt.Sprintf("PostgreSQL was installed but its cluster could not be created: %v", err)
			return nil
		}
	}
	unit := ""
	if exactUnit, exact := exactInstallUnit(req.ID, family, effectivePackage); exact {
		// A selected package has one exact service target. Never fall back to
		// another installed PHP major, postgresql.service or another PG
		// cluster: that would report success while starting a different
		// version than the operator selected.
		//
		// Seçilen paketin tek bir tam servis hedefi vardır. Başka kurulu PHP
		// major'una, postgresql.service'e veya başka PG cluster'ına asla düşme;
		// aksi hâlde operatörün seçtiğinden farklı sürüm başlatılıp başarı
		// bildirilirdi.
		if exactUnit == "" || !unitExistsWithExecutable(systemctl, exactUnit) {
			resp.Error = fmt.Sprintf("selected package %s did not provide its exact service unit", effectivePackage)
			return nil
		}
		unit = exactUnit
	} else {
		unit = a.firstPresentUnitWithExecutable(svc, systemctl)
	}
	// ClamAV's daemon waits for its first signatures (alpha.118 lab, D6,
	// rounds 1 and 2): freshclam starts first; the socket and daemon start
	// once main AND daily are on disk. A download that outlasts the bounded
	// wait ends "waiting", and a standard systemd path unit starts the
	// daemon when the signatures are complete (clamav_first_signatures.go).
	clamAVWaiting := false
	clamAVNote := ""
	if req.ID == "clamav" && unit != "" {
		ready, err := clamAVAwaitFirstSignatures(ctx, systemctl, svc.HelperUnits)
		if err != nil {
			resp.Error = fmt.Sprintf("helper service did not become ready: %v", err)
			return nil
		}
		clamAVWaiting = !ready
	}
	if unit != "" {
		var err error
		if req.ID == "clamav" && clamAVWaiting {
			clamAVWaiting, clamAVNote, err = clamAVArmFirstStart(ctx, systemctl, unit)
		} else if req.ID == "clamav" {
			clamAVNote, err = clamAVStartWithSignatures(ctx, systemctl, unit)
		} else if serviceUsesBINDPackageInstallGuard(req.ID) {
			// BIND's package-maintainer auto-start guard deliberately leaves both
			// distro unit names masked. The explicit panel configuration/switch
			// operation owns unmask + enable + start after publishing valid zones.
			err = nil
		} else if serviceStartsAfterPanelSetup(req.ID) {
			err = enableServiceForMutationWithExecutable(ctx, systemctl, unit, false)
		} else if apacheInstallLeavesUnitAsFound(req.ID, apacheInstalled) {
			// Fix round 4 (review 3A, M2): an Apache that was installed
			// before this job keeps its unit's enablement and activity
			// exactly as found (no enable, no start, no restart); readiness
			// alone enables and starts it, once its authority holds.
			err = nil
		} else {
			err = enableServiceForMutationWithExecutable(ctx, systemctl, unit, true)
		}
		if err != nil {
			resp.Error = fmt.Sprintf("service did not become ready: %v", err)
			return nil
		}
		resp.Unit = unit
	}
	// D-055 slice S2: Exim starts with its package's configuration and the
	// start is verified (the unit, its daemon, the listeners the configuration
	// names). A start that cannot be verified is the install's answer; the
	// unit stays enabled, so the owner's `systemctl start exim4` or the
	// Services page's Start is the same step again.
	eximNote := ""
	if req.ID == eximServiceID && family == "apt" && unit == eximUnitName {
		note, err := startInstalledExim(ctx, systemctl)
		if err != nil {
			resp.Error = fmt.Sprintf("Exim was installed but its start was not verified: %v", err)
			return nil
		}
		eximNote = note
	}
	// Bridge daemons come in their own packages with their own units, and
	// nothing else starts them: SpamAssassin's spamd scores a message handed
	// to it, but spamass-milter is what hands Postfix's mail over. Leaving it
	// stopped produced "installed", "Running", zero mail filtered.
	// Köprü daemon'ları kendi paketlerinde, kendi unit'leriyle gelir ve onları
	// başka hiçbir şey başlatmaz: SpamAssassin'in spamd'si kendisine verilen
	// iletiyi puanlar ama Postfix'in postasını uzatan spamass-milter'dır. Onu
	// durmuş bırakmak "kurulu", "Çalışıyor", süzülen posta sıfır üretiyordu.
	for _, h := range svc.HelperUnits {
		if req.LeaveHelpersOff && clamAVHelperLeftOff(ctx, systemctl, h) {
			continue
		}
		if unitExistsWithExecutable(systemctl, h) {
			if err := enableServiceForMutationWithExecutable(ctx, systemctl, h, true); err != nil {
				resp.Error = fmt.Sprintf("helper service did not become ready: %v", err)
				return nil
			}
		}
	}
	// ClamAV's daily definition one-shot beside the daemon (clamav_definition_timer.go).
	clamAVDefinitionTimerAfterInstall(ctx, req.ID, systemctl)
	// A mail virus scan its owner had switched off comes back when a person
	// asks for the antivirus again (Connect on the mail page). Setup never
	// installs a ClamAV that is already there.
	if req.ID == "clamav" {
		clamAVNote = joinNotes(clamAVNote, switchMailVirusScanOnAfterInstall(ctx))
	}

	// alpha.108: a PostgreSQL major runs as its own cluster on its own port;
	// the install proves that cluster answers and names its port.
	clusterProof := ""
	if svc.ID == "postgresql" && family == "apt" && pgVersionPackageRe.MatchString(effectivePackage) {
		proof, err := pgInstallProof(ctx, effectivePackage)
		if err != nil {
			resp.Error = err.Error()
			return nil
		}
		clusterProof = proof
	}

	resp.Installed = (!alreadyPresent || len(missingPackages) > 0) && !(apacheInstalled && len(missingPackages) == 0)
	if resp.Installed {
		resp.Detail = fmt.Sprintf("installed %s", strings.Join(pkgs, ", "))
	} else if apacheInstalled {
		resp.Detail = "Apache's package was already installed and CelikPanel may set it up; its unit was left as found (not enabled, started or restarted " +
			"here); readiness checks and repairs it next, and enables and starts it"
	} else {
		resp.Detail = fmt.Sprintf("verified and repaired %s", svc.Name)
	}
	if clusterProof != "" {
		resp.Detail += " — " + clusterProof
	}
	if len(skipped) > 0 {
		resp.Detail += fmt.Sprintf(" — not offered for this version: %s", strings.Join(skipped, ", "))
	}
	if clamAVWaiting {
		resp.Waiting = transport.InstallWaitingFirstSignatures
		resp.Detail += " — waiting for the first virus signature download; " + clamAVFirstStartPathUnit + " starts the daemon when it is complete"
	}
	if clamAVNote != "" {
		resp.Detail += " — " + clamAVNote
	}
	if eximNote != "" {
		resp.Detail += " — " + eximNote
	}
	// alpha.127: a PostgreSQL major installed beside the others (or again)
	// joins phpPgAdmin's server list, never over the owner's own edit.
	if svc.ID == "postgresql" && family == "apt" {
		if note := alignPHPPgAdminServers(); note != "" {
			resp.Detail += " — " + note
		}
	}
	// The database tool's units follow the engines present: the engine's
	// install ends with its Render, inside this held step (design §D.10).
	if note := dbManagerSys.renderAfterEngine(ctx, svc.ID); note != "" {
		resp.Detail += " — " + note
	}
	return nil
}

func serviceStartsAfterPanelSetup(serviceID string) bool {
	switch serviceID {
	case "pdns", "bind", "postfix", "dovecot", "wireguard":
		return true
	case eximServiceID:
		// D-055 slice S2: enabled here, started and verified by the install
		// step itself right after (startInstalledExim).
		return true
	default:
		return false
	}
}

func serviceUsesBINDPackageInstallGuard(serviceID string) bool {
	return serviceID == "bind"
}

// packageAvailable reports whether apt knows a package name at all, so an
// optional companion that a vendor does not publish for one version is skipped
// instead of failing the whole install.
// packageAvailable, apt'ın bir paket adını hiç tanıyıp tanımadığını bildirir;
// böylece vendor'ın bir sürüm için yayınlamadığı isteğe bağlı bir companion,
// tüm kurulumu düşürmek yerine atlanır.
func packageAvailable(name string) bool {
	profile, err := verifiedHostProfile("apt")
	if err != nil {
		return false
	}
	aptCache, err := executableForProfile(profile, "apt", "apt-cache")
	if err != nil {
		return false
	}
	return packageAvailableWithExecutable(name, aptCache)
}

func packageAvailableWithExecutable(name, aptCache string) bool {
	out, err := serviceMutationCommand(context.Background(), aptCache, "policy", name).Output()
	if err != nil {
		return false
	}
	// An unknown package prints nothing; a known one prints a stanza whose
	// Candidate is a real version rather than "(none)".
	// Bilinmeyen paket hiçbir şey basmaz; bilinen paket, Candidate'i "(none)"
	// değil gerçek bir sürüm olan bir kayıt basar.
	text := strings.TrimSpace(string(out))
	if text == "" {
		return false
	}
	for _, line := range strings.Split(text, "\n") {
		if s := strings.TrimSpace(line); strings.HasPrefix(s, "Candidate:") {
			return strings.TrimSpace(strings.TrimPrefix(s, "Candidate:")) != "(none)"
		}
	}
	return false
}

// unitCanonicalName asks systemd what a unit name really resolves to. For a
// plain unit the answer is itself; for an alias it is the target
// ("redis.service" -> "valkey.service"). Returns "" when systemd cannot say.
// unitCanonicalName, bir unit adının gerçekte neye çözüldüğünü systemd'ye
// sorar. Düz bir unit için cevap kendisidir; takma ad için hedeftir
// ("redis.service" -> "valkey.service"). systemd söyleyemezse "" döner.
func unitCanonicalName(unit string) string {
	profile, err := verifiedHostProfileForAnyFamily()
	if err != nil {
		return ""
	}
	systemctl, err := executableForProfile(profile, string(profile.PackageManager), "systemctl")
	if err != nil {
		return ""
	}
	return unitCanonicalNameWithExecutable(systemctl, unit)
}

func unitCanonicalNameWithExecutable(systemctl, unit string) string {
	out, err := serviceMutationCommand(context.Background(), systemctl, "show", unit+".service", "-p", "Id", "--value").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(strings.TrimSpace(string(out)), ".service")
}

// unitProvesInstalled decides whether the presence of `unit` really proves
// this component is installed, given what systemd says the name resolves to.
// Separated from the exec call so the RULE can be tested without systemd.
//
// - canonical == "" : systemd could not say; trust the name (a plain unit).
// - canonical == unit : a real unit of its own. Installed.
// - canonical is one of OUR names : still ours, just a second name for it.
// - otherwise : the name is an alias for somebody else's unit. Not ours.
//
// unitProvesInstalled, `unit`in varlığının bu bileşenin kurulu olduğunu
// gerçekten kanıtlayıp kanıtlamadığına, systemd'nin adı neye çözdüğüne bakarak
// karar verir. exec çağrısından ayrıdır ki KURAL systemd olmadan test
// edilebilsin.
func unitProvesInstalled(unit, canonical string, systemNames []string) bool {
	if canonical == "" || canonical == unit {
		return true
	}
	return containsString(systemNames, canonical)
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

// unitExists reports whether systemd knows a unit by exactly this name.
// unitExists, systemd'nin tam bu adda bir unit tanıyıp tanımadığını bildirir.
func unitExists(name string) bool {
	profile, err := verifiedHostProfileForAnyFamily()
	if err != nil {
		return false
	}
	systemctl, err := executableForProfile(profile, string(profile.PackageManager), "systemctl")
	if err != nil {
		return false
	}
	return unitExistsWithExecutable(systemctl, name)
}

func unitExistsWithExecutable(systemctl, name string) bool {
	if templateInstanceUnit(name) {
		// alpha.107 (real-system run): list-unit-files names the template
		// (postgresql@.service), never an instance such as
		// postgresql@17-main; an instance exists when systemd loads it.
		// Şablon örneği list-unit-files'ta görünmez; systemd yüklüyorsa vardır.
		out, err := serviceMutationCommand(context.Background(), systemctl, "show", "--property=LoadState", "--value", name+".service").Output()
		return err == nil && strings.TrimSpace(string(out)) == "loaded"
	}
	out, err := serviceMutationCommand(context.Background(), systemctl, "list-unit-files", name+".service", "--no-legend").Output()
	return err == nil && strings.TrimSpace(string(out)) != ""
}

// templateInstanceUnit is "name@instance", not a template "name@".
func templateInstanceUnit(name string) bool {
	at := strings.Index(name, "@")
	return at > 0 && at < len(name)-1
}

// unitNamesMatching reads systemctl's unit listings (list-unit-files and
// list-units) and keeps the service names the pattern matches. A template
// ("postgresql@") is never a unit to stop or start: before alpha.107 its name
// reached the removal, which then refused because "postgresql@" has no state.
// Şablon adı ("postgresql@") durdurulacak bir unit değildir.
func unitNamesMatching(re *regexp.Regexp, listings ...string) []string {
	seen := map[string]bool{}
	var units []string
	for _, listing := range listings {
		for _, line := range strings.Split(listing, "\n") {
			fields := strings.Fields(line)
			if len(fields) == 0 || !strings.HasSuffix(fields[0], ".service") {
				continue
			}
			name := strings.TrimSuffix(fields[0], ".service")
			if strings.HasSuffix(name, "@") || seen[name] || !re.MatchString(name) {
				continue
			}
			seen[name] = true
			units = append(units, name)
		}
	}
	return units
}

type UninstallServiceResponse = transport.UninstallServiceResponse

// serviceUninstallOps keeps privileged host operations behind one narrow
// boundary. Production supplies fixed argv commands; tests supply recorders so
// partial-mutation and package-selection contracts are exercised without
// touching the test host.
// serviceUninstallOps, yetkili makine işlemlerini tek ve dar bir sınırın
// arkasında tutar. Üretim sabit argv komutları, testler ise test makinesine
// dokunmadan kısmi değişiklik ve paket seçimi sözleşmelerini sınayan
// kaydediciler sağlar.
type serviceUninstallOps struct {
	detectPackageFamily func() string
	packageInstalled    func(string) bool
	unitExists          func(string) bool
	unitsMatching       func(string) []string
	disableUnit         func(string) error
	// unitState reads a unit's state as the owner left it, before the
	// removal stops it; restoreUnit puts back exactly that when the removal
	// is refused after the stop (alpha.104): a unit the owner had disabled
	// or stopped is not enabled or started.
	unitState   func(string) (unitRuntimeState, error)
	restoreUnit func(unitRuntimeState) error
	// removePackages plans the removal with the package manager's own
	// simulation, refuses collateral before anything changes, then runs
	// beforeRemoval (stopping units) and the real removal under one package
	// lock (alpha.104, guardedRemovePackagesContext).
	removePackages        func(string, packageRemovalRequest, removalHooks) (packageRemovalPlan, string, error)
	installedRepoPackages func(*core.ManagedService) ([]string, error)
	// boundPHPTools lists the tools (webmail, phpMyAdmin, phpPgAdmin) served
	// from a PHP version ("" = from any PHP-FPM socket).
	boundPHPTools func(string) []string
	// postgresqlHolds names the PostgreSQL clusters of a major ("" = every
	// major) that hold user databases, and those that could not be asked
	// (alpha.108).
	postgresqlHolds func(major string) (held, unknown []string)
	// alpha.130 (no leftovers): the clusters of a PostgreSQL removal, kept
	// in an archive first when they hold anything beyond what initdb made
	// (their files, after the units stopped), and their own files removed
	// after the packages are purged. nil keeps the data (tests, previews).
	postgresqlClusters func(major string) ([]transport.PostgreSQLCluster, error)
	// dpkgStates reads dpkg's installed and config-files-only packages.
	dpkgStates              func() ([]dpkgPackageState, error)
	preparePGClusterRemoval func(transport.PostgreSQLCluster) (archive string, err error)
	removePGClusterFiles    func(transport.PostgreSQLCluster) ([]string, error)
	discardPGArchive        func(path string)
	// ctx bounds the steps after the removal (nil: background).
	ctx context.Context
	// keepOwnerFiles copies the owner's files a purge may reach aside
	// (alpha.130 lab; nil: none, tests and previews).
	keepOwnerFiles func(component string, packages, units []string) (*ownerFilesKeep, error)
	// beforeStop runs once the package manager's simulation has accepted the
	// removal and before anything is stopped (23 Dec 2026: mail is taken off
	// the antivirus first). An error refuses the removal with nothing
	// changed.
	beforeStop func() error
}

func (o serviceUninstallOps) context() context.Context {
	if o.ctx == nil {
		return context.Background()
	}
	return o.ctx
}

func defaultServiceUninstallOps(ctx context.Context) (serviceUninstallOps, error) {
	profile, err := verifiedHostProfileForAnyFamily()
	if err != nil {
		return serviceUninstallOps{}, err
	}
	family := string(profile.PackageManager)
	systemctl, err := executableForProfile(profile, family, "systemctl")
	if err != nil {
		return serviceUninstallOps{}, err
	}
	return serviceUninstallOps{
		detectPackageFamily: func() string { return family },
		packageInstalled:    func(pkg string) bool { return packageInstalledForProfile(profile, pkg) },
		unitExists:          func(unit string) bool { return unitExistsWithExecutable(systemctl, unit) },
		unitsMatching:       func(pattern string) []string { return unitsMatchingWithExecutable(systemctl, pattern) },
		disableUnit: func(unit string) error {
			_, err := runServiceMutationCombinedOutput(ctx, systemctl, "disable", "--now", unit)
			return err
		},
		unitState: func(unit string) (unitRuntimeState, error) {
			out, err := serviceMutationCommand(ctx, systemctl, "show", "--property=Id", "--property=UnitFileState", "--property=ActiveState", unit).Output()
			if err != nil {
				return unitRuntimeState{}, err
			}
			return parseUnitRuntimeState(unit, string(out))
		},
		restoreUnit: func(state unitRuntimeState) error {
			for _, args := range unitRestoreCommands(state) {
				out, err := runServiceMutationCombinedOutput(ctx, systemctl, args...)
				if err != nil {
					return errors.New(commandFailureDetail("systemctl "+strings.Join(args, " "), out, err))
				}
			}
			return nil
		},
		removePackages: func(family string, request packageRemovalRequest, hooks removalHooks) (packageRemovalPlan, string, error) {
			return guardedRemovePackagesContext(ctx, family, request, hooks)
		},
		installedRepoPackages: func(service *core.ManagedService) ([]string, error) {
			if family != "apt" {
				return nil, fmt.Errorf("installed repo package discovery requires apt")
			}
			dpkgQuery, err := executableForProfile(profile, family, "dpkg-query")
			if err != nil {
				return nil, err
			}
			return installedRepoPackagesForServiceWithExecutable(ctx, service, dpkgQuery)
		},
		boundPHPTools: phpToolsBoundToVersion,
		postgresqlHolds: func(major string) ([]string, []string) {
			return pgRemovalHolds(ctx, pgClusterHostActive(), major)
		},
		postgresqlClusters: func(major string) ([]transport.PostgreSQLCluster, error) {
			return pgClustersOfMajor(ctx, pgClusterHostActive(), major)
		},
		preparePGClusterRemoval: func(cluster transport.PostgreSQLCluster) (string, error) {
			return preparePGClusterRemoval(cluster, pgClusterHostActive().freeBytes)
		},
		removePGClusterFiles: removePGLeftoverFiles,
		dpkgStates:           func() ([]dpkgPackageState, error) { return readDpkgStates() },
		ctx:                  ctx,
		keepOwnerFiles: func(component string, packages, units []string) (*ownerFilesKeep, error) {
			status, err := os.Open(dpkgStatusPath)
			if err != nil {
				return nil, err
			}
			defer status.Close()
			return keepOwnerFiles(component, packages, units, io.LimitReader(status, repoListsReadCap))
		},
		discardPGArchive: func(path string) { _ = os.Remove(path) },
	}, nil
}

// unitRuntimeState is a unit as the owner left it before a removal stopped
// it. ID is the unit's own name: an alias resolves to it (systemctl show
// reports the real unit's properties).
// Bir kaldırmanın durdurmasından önce sahibin bıraktığı biçimiyle unit.
type unitRuntimeState struct {
	ID      string
	Enabled bool
	Active  bool
}

func parseUnitRuntimeState(name, out string) (unitRuntimeState, error) {
	state := unitRuntimeState{}
	seen := 0
	for _, line := range strings.Split(out, "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok {
			continue
		}
		switch key {
		case "Id":
			state.ID = value
			seen++
		case "UnitFileState":
			state.Enabled = value == "enabled"
			seen++
		case "ActiveState":
			state.Active = value == "active" || value == "activating" || value == "reloading"
			seen++
		}
	}
	if seen != 3 || state.ID == "" {
		return unitRuntimeState{}, fmt.Errorf("systemctl show %s did not report its state", name)
	}
	return state, nil
}

// unitRestoreCommands puts back exactly the recorded state: enabled again
// only if it was enabled, started again only if it was running.
func unitRestoreCommands(state unitRuntimeState) [][]string {
	var commands [][]string
	if state.Enabled {
		commands = append(commands, []string{"enable", state.ID})
	}
	if state.Active {
		commands = append(commands, []string{"start", state.ID})
	}
	return commands
}

// failUninstallRemoval preserves the critical distinction between a refusal
// before mutation and a package purge that failed after units were stopped.
// failUninstallRemoval, değişiklik öncesi ret ile unit'ler durdurulduktan sonra
// başarısız olan paket kaldırmayı birbirinden ayıran kritik bilgiyi korur.
func failUninstallRemoval(resp *UninstallServiceResponse, err error, mutationApplied bool) {
	resp.Error = fmt.Sprintf("package removal failed: %v", err)
	resp.PartialSuccess = mutationApplied
	resp.MutationApplied = mutationApplied
}

// failUninstallDisable is deliberately fail-closed. `systemctl disable --now`
// may stop a unit before a later disable step fails, so every attempted
// stop/disable error means the host state may already have changed. Package
// removal must not continue from that uncertain state.
// failUninstallDisable bilerek güvenli biçimde kapalı davranır. `systemctl
// disable --now`, daha sonraki devre dışı bırakma adımı başarısız olmadan önce
// unit'i durdurmuş olabilir. Bu nedenle denenen her stop/disable hatası makine
// durumunun değişmiş olabileceği anlamına gelir; paket kaldırma sürdürülmez.
func failUninstallDisable(resp *UninstallServiceResponse, unit string, err error) {
	resp.Error = fmt.Sprintf(
		"failed to stop and disable %s; service state may have changed: %v",
		unit,
		err,
	)
	resp.PartialSuccess = true
	resp.MutationApplied = true
}

func uniquePackageNames(packages []string) []string {
	seen := make(map[string]struct{}, len(packages))
	out := make([]string, 0, len(packages))
	for _, raw := range packages {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if _, exists := seen[name]; exists {
			continue
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	return out
}

// carriedRemoveAnswer is the carried kind's removal answer. A Remove that
// found nothing to stop or remove changed nothing: Removed with
// MutationApplied false, as for a package that is not installed (fix round
// 3).
func carriedRemoveAnswer(r transport.DBManagerResponse, resp *UninstallServiceResponse) {
	resp.Removed, resp.MutationApplied, resp.Detail = r.OK, r.OK && !r.NothingToRemove, dbManagerOutcomeText(r)
	if !r.OK {
		resp.Error, resp.ErrorCode = resp.Detail, r.Code
	}
	// S3 fix round 1 (decision 9): the files the removal left with the
	// server's owner (he changed or replaced them) are named the way every
	// removal names the owner's files it kept.
	for _, f := range r.Files {
		if f.Outcome == "kept" {
			resp.OwnerFilesKept = append(resp.OwnerFilesKept, f.Path)
		}
	}
}

// UninstallService stops and disables a managed service, then purges its
// packages — the mirror of InstallService, for shrinking the attack surface.
// Every installed service is code that can be exploited; the operator must be
// able to take one back off, not only add it. Refuses services we never
// install (protects nothing) and reports a not-installed service honestly.
// UninstallService, yönetilen bir servisi durdurur, devre dışı bırakır ve
// paketlerini purge eder — InstallService'in aynası, saldırı yüzeyini
// küçültmek için. Kurulu her servis sömürülebilir koddur; operatör bir
// servisi yalnız ekleyebilmemeli, geri de alabilmeli.
func (a *Agent) UninstallService(req *InstallServiceRequest, resp *UninstallServiceResponse) error {
	*resp = UninstallServiceResponse{}
	if req == nil {
		resp.Error = "missing request"
		return nil
	}
	serviceID := req.ID
	packageName := req.Package
	svc := core.GetManagedServiceByID(serviceID)
	if serviceID == core.DBManagerServiceID {
		svc = &core.DBManagerComponent
		if refusal := carriedSelectionRefusal(req); refusal != "" {
			resp.Error = refusal
			return nil
		}
	}
	if svc == nil {
		resp.Error = "unknown service"
		return nil
	}
	if refusal := genericDNSEngineMutationRefusal(svc); refusal != "" {
		resp.Error = refusal
		return nil
	}
	if refusal := nativeCronRemovalRefusal(svc); refusal != "" {
		resp.Error = refusal
		return nil
	}
	// Reject an invalid catalogue/package selection before asking for a
	// privileged lease. This is pure input validation and mirrors InstallService.
	// Geçersiz katalog/paket seçimini ayrıcalıklı lease istemeden önce reddet.
	// Bu yalnızca girdi doğrulamasıdır ve InstallService akışını yansıtır.
	if packageName != "" {
		if _, err := validateRepoPackageSelection(svc, packageName); err != nil {
			resp.Error = err.Error()
			return nil
		}
	}
	authorizedReq := *req
	authorizedReq.ID = svc.ID
	authorizedReq.Package = packageName
	req = &authorizedReq
	ctx, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepUninstallService, svc.ID, packageName, "uninstall"),
	)
	if err != nil {
		*resp = UninstallServiceResponse{Error: err.Error()}
		return nil
	}
	defer finishStep()
	if svc.Carried() {
		carriedRemoveAnswer(dbManagerSys.Remove(ctx), resp)
		return nil
	}
	return a.uninstallServiceHeld(ctx, req, svc, resp)
}

// uninstallServiceHeld is UninstallService's work for a package component
// under its held mutation step (D-055 slice S2: the disposable-VM evidence
// calls it directly, as installServiceWith).
// uninstallServiceHeld, UninstallService'in tutulan adım altındaki işidir.
func (a *Agent) uninstallServiceHeld(ctx context.Context, req *InstallServiceRequest, svc *core.ManagedService, resp *UninstallServiceResponse) error {
	packageName := req.Package
	ops, err := defaultServiceUninstallOps(ctx)
	if err != nil {
		resp.Error = fmt.Sprintf("detect host platform: %v", err)
		return nil
	}
	if err := releasePackageStartGuardForRemoval(ctx, svc.ID); err != nil {
		resp.Error = fmt.Sprintf("the units an unfinished install of %s left masked could not be released, so nothing was removed: %v", svc.Name, err)
		return nil
	}
	var mailVirus mailVirusRemoval
	if core.FillsSeat(svc.ID, core.SeatAntivirus) {
		ops.beforeStop = func() error { return mailVirus.disconnect(ctx) }
	}
	err = a.uninstallServiceWithOps(req, resp, ops)
	if note := mailVirus.finish(ctx, resp.Removed); note != "" {
		if resp.Error != "" {
			resp.Error += "; " + note
		} else {
			resp.Detail += " — " + note
		}
	}
	if resp.Removed && svc.ID == "postfix" {
		if note := removeMailVirusScanAfterPostfix(ctx); note != "" {
			resp.Detail += " — " + note
		}
	}
	// The path unit that would start ClamAV after its first signatures
	// goes with ClamAV (only the files CelikPanel wrote unchanged).
	// alpha.127: a removed PostgreSQL major leaves phpPgAdmin's server list
	// (its kept cluster no longer answers), never over the owner's own edit.
	if err == nil && resp.Removed && svc.ID == "postgresql" {
		if note := alignPHPPgAdminServers(); note != "" {
			resp.Detail += " — " + note
		}
	}
	// The database tool's units follow the engines present: the engine's
	// removal ends with its Render, inside this held step (design §D.10).
	if err == nil && resp.Removed {
		if note := dbManagerSys.renderAfterEngine(ctx, svc.ID); note != "" {
			resp.Detail += " — " + note
		}
	}
	// alpha.130 (no leftovers): a mail component's removal takes the files
	// CelikPanel wrote for it, never one the owner changed.
	if err == nil && resp.Removed && packageName == "" {
		if cleanup := removalCleanupFor(svc.ID, ops.detectPackageFamily()); len(cleanup.files)+len(cleanup.dirs) > 0 {
			removed, kept, notes := runRemovalCleanup(ctx, cleanup, hostRemovalCleanupOps())
			if detail := removalCleanupDetail(removed, kept, notes); detail != "" {
				resp.Detail += " — " + detail
			}
		}
	}
	// D-055 (A1a, fix round 3): once the Agent's own removal of Apache has
	// removed the package, CelikPanel's install record goes with it (the next
	// install begins a new one).
	if err == nil && resp.Removed && packageName == "" && svc.ID == webServerApache {
		if note := apacheAfterRemoval(ctx, apacheHostRunner); note != "" {
			resp.Detail += " — " + note
		}
	}
	if err == nil && resp.Removed && svc.ID == "clamav" {
		if systemctl, resolveErr := serviceMutationSystemctlResolver(); resolveErr == nil {
			if note := clamAVRetireFirstStart(ctx, systemctl); note != "" {
				resp.Detail += " — " + note
			}
		}
	}
	// D-055 slice S2: after Exim's removal the chooser must read no Exim;
	// what it reads otherwise is said, never left as a silent success.
	if err == nil && resp.Removed && svc.ID == eximServiceID {
		// A unit that had failed before its removal stays listed by systemd
		// as "not-found failed" until its failed state is reset (measured on
		// Debian 13, fix round 1); nothing is left to stop, so this only
		// clears that record, and only when the unit is gone: a unit file
		// the owner wrote keeps its failed state (review of fix round 1,
		// item 5).
		if systemctl, resolveErr := serviceMutationSystemctlResolver(); resolveErr == nil {
			eximForgetFailedUnit(func() (string, error) {
				out, err := serviceMutationCommand(ctx, systemctl, "show", eximUnitName+".service", "--property=LoadState", "--value").Output()
				return strings.TrimSpace(string(out)), err
			}, func() {
				_, _ = runServiceMutationCombinedOutput(ctx, systemctl, "reset-failed", eximUnitName)
			})
		}
		if note := a.eximAfterRemoval(); note != "" {
			resp.Detail += " — " + note
		}
	}
	return err
}

// serviceRemovalWork is everything a removal will do, computed read-only
// before anything changes; the uninstall and the read-only preview share it.
// serviceRemovalWork, bir kaldırmanın yapacağı her şeydir; hiçbir şey
// değişmeden salt-okur hesaplanır. Kaldırma ve önizleme bunu paylaşır.
type serviceRemovalWork struct {
	family  string
	request packageRemovalRequest
	// units are stopped and disabled, in order, before the packages go.
	units []string
	// notInstalled: the selected version is not installed; nothing to do.
	notInstalled string
	// boundTools are PHP tools served from the PHP being removed.
	boundTools []string
}

// planServiceRemovalWork resolves the packages, units and safeguards of a
// removal without changing the host. A non-empty refusal is the answer.
func planServiceRemovalWork(svc *core.ManagedService, packageName string, ops serviceUninstallOps) (serviceRemovalWork, string) {
	// Apply the same catalogue boundary as install before any package-manager
	// detection or installed-package query.
	// Paket-yöneticisi algılama veya kurulu-paket sorgusundan önce kurulumla aynı
	// katalog sınırını uygula.
	var selectedPackageMatch []string
	if packageName != "" {
		var err error
		selectedPackageMatch, err = validateRepoPackageSelection(svc, packageName)
		if err != nil {
			return serviceRemovalWork{}, err.Error()
		}
	}

	family := ops.detectPackageFamily()
	work := serviceRemovalWork{family: family}

	// Version pick (B3d): remove ONE version of a runtime, the mirror of the
	// install pick. Same gates as install: the service must have a Repo, the
	// package must match its PackagePattern, apt only. Companions go with it
	// ({v}-cli, {v}-mysql… — orphaned config-only leftovers are what made
	// "did I really remove 8.3?" unanswerable on classic panels).
	// Sürüm seçimi (B3d): bir runtime'ın TEK sürümünü kaldır — kurulum
	// seçiminin aynası. Kapılar aynı: serviste Repo olmalı, paket
	// PackagePattern'e uymalı, yalnız apt. Yol arkadaşları da gider.
	if packageName != "" {
		if family != "apt" {
			return work, "per-version removal is only supported on apt-based systems"
		}
		if !ops.packageInstalled(packageName) {
			work.notInstalled = fmt.Sprintf("%s is not installed", packageName)
			return work, ""
		}
		versionPrefix := ""
		if len(selectedPackageMatch) > 1 {
			versionPrefix = selectedPackageMatch[1]
		}
		pkgs := []string{packageName}
		for _, tpl := range svc.Repo.VersionCompanions {
			name := strings.ReplaceAll(tpl, "{v}", versionPrefix)
			if ops.packageInstalled(name) {
				pkgs = append(pkgs, name)
			}
		}
		// Resolve the exact daemon target independently from the package name;
		// PostgreSQL's postgresql-17 package owns postgresql@17-main.
		// Tam daemon hedefini paket adından bağımsız çöz; PostgreSQL'in
		// postgresql-17 paketi postgresql@17-main unit'ine sahiptir.
		if exactUnit, exact := exactInstallUnit(svc.ID, family, packageName); exact {
			if exactUnit == "" {
				return work, "selected package has no valid exact service unit"
			}
			if ops.unitExists(exactUnit) {
				work.units = append(work.units, exactUnit)
			}
		}
		prefix := versionPrefix
		if prefix == "" {
			prefix = packageName
		}
		pkgs = append(pkgs, pgVersionClientPackages(svc, []string{packageName}, ops.packageInstalled)...)
		pkgs = uniquePackageNames(pkgs)
		work.request = packageRemovalRequest{
			Packages:           pkgs,
			VersionPrefixes:    []string{prefix},
			ProtectedComponent: catalogueProtectedComponent(family, packageNameSet(pkgs)),
			KeepData:           removalKeepsDataOn(svc, family),
		}
		if svc.ID == "php-fpm" && ops.boundPHPTools != nil {
			work.boundTools = ops.boundPHPTools(strings.TrimPrefix(versionPrefix, "php"))
		}
		return work, ""
	}

	pkgs := append([]string(nil), svc.Packages[family]...)
	if eximRecognisedByPackage(svc, family) {
		// D-055 slice S2: whichever of Exim's daemons is there (CelikPanel's
		// heavy one, Debian's light one) goes with exim4-base and
		// exim4-config, purged: a plain remove leaves the init script and
		// the exim4.service systemd generates from it. A package of the set
		// that is not installed is not named to apt.
		pkgs = eximRemovalPackages(svc, family, ops.packageInstalled)
	}
	// 23 Dec 2026: the bridge between ClamAV and Postfix serves nothing once
	// either is gone. With Postfix it goes only where CelikPanel runs it.
	if family == "apt" && ops.packageInstalled(clamAVBridgePackage) &&
		(svc.ID == "clamav" || svc.ID == "postfix" && fileExistsAgent(mailVirusUnitPath())) {
		pkgs = append(pkgs, clamAVBridgePackage)
	}
	if len(pkgs) == 0 {
		return work, fmt.Sprintf("%s cannot be removed automatically on this system yet", svc.Name)
	}

	// Discover catalogue-matching apt packages before stopping anything. The
	// query is package-manager truth, not a systemd-name guess: in particular,
	// postgresql@17-main must add postgresql-17, never the unit string itself.
	// Herhangi bir şeyi durdurmadan önce katalogla eşleşen apt paketlerini bul.
	// Sorgu systemd adı tahmini değil, paket yöneticisi gerçeğidir; özellikle
	// postgresql@17-main, unit dizgesini değil postgresql-17 paketini eklemelidir.
	var prefixes []string
	if core.UninstallPurgesAllVersions(svc, family) {
		repoPackages, err := ops.installedRepoPackages(svc)
		if err != nil {
			return work, fmt.Sprintf("installed package discovery failed: %v", err)
		}
		pkgs = append(pkgs, repoPackages...)
		re, err := regexp.Compile(svc.Repo.PackagePattern)
		if err != nil {
			return work, "invalid catalogue package pattern"
		}
		for _, pkg := range repoPackages {
			match := re.FindStringSubmatch(pkg)
			if match == nil {
				continue
			}
			if len(match) > 1 {
				prefixes = append(prefixes, match[1])
				for _, tpl := range svc.Repo.VersionCompanions {
					companion := strings.ReplaceAll(tpl, "{v}", match[1])
					if ops.packageInstalled(companion) {
						pkgs = append(pkgs, companion)
					}
				}
			} else {
				prefixes = append(prefixes, match[0])
			}
		}
		pkgs = append(pkgs, pgVersionClientPackages(svc, repoPackages, ops.packageInstalled)...)
		pkgs = append(pkgs, pgMovingPackages(svc, ops.packageInstalled)...)
		// alpha.130 lab: what earlier removals and a PGDG install left goes
		// too (rc packages, clients, the shared postgresql-common pair).
		if svc.ID == "postgresql" && family == "apt" && ops.dpkgStates != nil {
			if states, err := ops.dpkgStates(); err == nil {
				extra, extraPrefixes := pgWholeRemovalExtras(states)
				pkgs = append(pkgs, extra...)
				prefixes = append(prefixes, extraPrefixes...)
			}
		}
	}
	pkgs = uniquePackageNames(pkgs)

	// Stop + disable every present unit first, so purge does not fight a
	// running process. Template instances ("wg-quick@wg0") are handled by
	// their exact SystemNames entry; pattern-matched units (php8.3-fpm from
	// Sury) are stopped AND their packages added to the purge — before B3d,
	// uninstalling php-fpm removed only the meta package and left every
	// versioned daemon installed, running and serving. Since alpha.104 the
	// units are stopped only after the package manager's simulation has
	// accepted the removal.
	// Önce mevcut her unit'i durdur + devre dışı bırak ki purge çalışan bir
	// süreçle boğuşmasın; alpha.104'ten beri yalnız benzetim kaldırmayı kabul
	// ettikten sonra.
	for _, unit := range append(append([]string{}, svc.SystemNames...), svc.HelperUnits...) {
		// Catalogue entries include distribution-specific alternatives (for
		// example redis-server/redis). Only an existing unit is an attempted
		// mutation; once attempted, any error is state-uncertain and aborts.
		// Katalog girdileri dağıtıma özgü alternatifler içerir (örneğin
		// redis-server/redis). Yalnız var olan bir unit için değişiklik denenir;
		// denendikten sonra her hata durumu belirsiz sayılır ve işlem kesilir.
		if ops.unitExists(unit) {
			work.units = append(work.units, unit)
		}
	}
	if svc.SystemNamePattern != "" {
		work.units = append(work.units, ops.unitsMatching(svc.SystemNamePattern)...)
	}
	work.request = packageRemovalRequest{
		Packages:           pkgs,
		VersionPrefixes:    prefixes,
		ProtectedComponent: catalogueProtectedComponent(family, packageNameSet(pkgs)),
		KeepData:           removalKeepsDataOn(svc, family),
	}
	// The one package Exim's removal takes along on the owner's
	// confirmation (exim_removal.go); no other removal has any.
	if eximRecognisedByPackage(svc, family) {
		work.request.Confirmable = eximRemovalConfirmable(family)
		// Those of them that are installed are named in the purge itself, so
		// the package manager has no reason to install another mail server
		// to keep them (Ubuntu 26.04, 19 December 2026); they still go only
		// on the owner's confirmation (confirmationRefusal).
		// Kurulu olanlar purge'de adıyla geçer; yine yalnız onayla giderler.
		for _, name := range work.request.Confirmable {
			if ops.packageInstalled(name) {
				work.request.ConfirmableInstalled = append(work.request.ConfirmableInstalled, name)
			}
		}
	}
	if svc.ID == "php-fpm" && ops.boundPHPTools != nil {
		work.boundTools = ops.boundPHPTools("")
	}
	return work, ""
}

func packageNameSet(packages []string) map[string]bool {
	set := make(map[string]bool, len(packages))
	for _, p := range packages {
		set[p] = true
	}
	return set
}

func boundToolsRefusal(tools []string, version string) string {
	names := make([]string, 0, len(tools))
	for _, tool := range tools {
		names = append(names, phpToolDisplayName(tool))
	}
	if version == "" {
		return fmt.Sprintf("%s run on PHP-FPM; remove them first or keep PHP-FPM; nothing was changed", strings.Join(names, ", "))
	}
	return fmt.Sprintf("%s run on PHP %s; move them to another PHP version first or keep this version; nothing was changed", strings.Join(names, ", "), version)
}

func (a *Agent) uninstallServiceWithOps(
	req *InstallServiceRequest,
	resp *UninstallServiceResponse,
	ops serviceUninstallOps,
) error {
	if req == nil {
		resp.Error = "missing request"
		return nil
	}
	svc := core.GetManagedServiceByID(req.ID)
	if svc == nil {
		resp.Error = "unknown service"
		return nil
	}
	if refusal := genericDNSEngineMutationRefusal(svc); refusal != "" {
		resp.Error = refusal
		return nil
	}
	if refusal := nativeCronRemovalRefusal(svc); refusal != "" {
		resp.Error = refusal
		return nil
	}

	work, refusal := planServiceRemovalWork(svc, req.Package, ops)
	if refusal != "" {
		resp.Error = refusal
		return nil
	}
	// The packages the owner confirmed to go with it are checked against the
	// Agent's own list for this removal before anything else; the plan and
	// both re-checks must then take exactly them (guardedRemovePackagesLocked).
	// Sahibin onayladığı paketler Agent'ın kendi listesine göre denetlenir.
	confirmed, refusal := confirmedRemovals(req.ConfirmedRemovals, work.request.Confirmable)
	if refusal != "" {
		resp.Error, resp.ErrorCode = refusal, errCodeRemovalNotConfirmable
		return nil
	}
	work.request.Confirmed = confirmed
	if work.notInstalled != "" {
		resp.Removed = true
		resp.Detail = work.notInstalled
		return nil
	}
	// A PHP version webmail or a database tool runs on is not removed: they
	// would stop working and nothing would say so (alpha.104).
	// Web postası ya da bir veritabanı aracının koştuğu PHP sürümü kaldırılmaz.
	if len(work.boundTools) > 0 {
		version := ""
		if req.Package != "" {
			version = strings.TrimSuffix(strings.TrimPrefix(req.Package, "php"), "-fpm")
		}
		resp.Error = boundToolsRefusal(work.boundTools, version)
		resp.ErrorCode = errCodeRemovalToolsBound
		resp.BoundTools = work.boundTools
		return nil
	}
	// A PostgreSQL major whose cluster still holds databases is not removed
	// (alpha.108, D-038 §2): they are named, and moved or removed first.
	// alpha.130 (no leftovers): the clusters of the removed major(s) go
	// with their packages. The check above proved they hold no database;
	// whatever else they hold beyond what initdb made is archived first.
	var pgDrop []transport.PostgreSQLCluster
	pgClustersGo := false
	if major, ok := pgRemovalMajor(svc, req.Package); ok && work.family == "apt" && ops.postgresqlHolds != nil {
		if code, message := pgRemovalRefusal(ops.postgresqlHolds(major)); code != "" {
			resp.Error, resp.ErrorCode = message, code
			return nil
		}
		if ops.postgresqlClusters != nil && ops.preparePGClusterRemoval != nil && ops.removePGClusterFiles != nil {
			clusters, err := ops.postgresqlClusters(major)
			if err != nil {
				resp.Error = fmt.Sprintf("the PostgreSQL clusters could not be read, so nothing was changed: %v", err)
				return nil
			}
			pgDrop, pgClustersGo = clusters, true
		}
	}
	if !pgClustersGo && svc.ID == "postgresql" && work.family == "apt" {
		// Without the clusters' own steps the data stays (alpha.107).
		work.request.KeepData = true
	}
	var ownerKeep *ownerFilesKeep
	purges := work.family == "apt" && !work.request.KeepData && ops.keepOwnerFiles != nil
	keepUnits := append(append(append([]string{}, work.units...), svc.SystemNames...), svc.HelperUnits...)
	var pgArchives []string
	discardArchives := func() {
		ownerKeep.discard()
		ownerKeep = nil
		for _, path := range pgArchives {
			if ops.discardPGArchive != nil {
				ops.discardPGArchive(path)
			}
		}
		pgArchives = nil
	}

	// Each unit's state as the owner left it, read before anything stops,
	// so a refusal after the stop puts back exactly that (alpha.104).
	// Her unit'in sahibin bıraktığı durumu; ret sonrası tam o geri konur.
	states := map[string]unitRuntimeState{}
	if ops.unitState != nil {
		for _, unit := range work.units {
			state, err := ops.unitState(unit)
			if err != nil {
				resp.Error = fmt.Sprintf("the state of %s could not be read, so nothing was changed: %v", unit, err)
				return nil
			}
			states[unit] = state
		}
	}

	var disableErr error
	disableFailedUnit := ""
	var stopped []string
	restartStopped := func() error {
		if ops.restoreUnit == nil {
			return nil
		}
		var failures []string
		for _, unit := range stopped {
			state, ok := states[unit]
			if !ok {
				failures = append(failures, unit+": its earlier state was not read")
				continue
			}
			if err := ops.restoreUnit(state); err != nil {
				failures = append(failures, err.Error())
			}
		}
		if len(failures) > 0 {
			return errors.New(strings.Join(failures, "; "))
		}
		return nil
	}
	plan, _, err := ops.removePackages(work.family, work.request, removalHooks{
		stop: func() error {
			if ops.beforeStop != nil {
				if err := ops.beforeStop(); err != nil {
					return mailVirusRemovalRefusal(svc.Name, err)
				}
			}
			for _, unit := range work.units {
				if err := ops.disableUnit(unit); err != nil {
					disableErr, disableFailedUnit = err, unit
					return err
				}
				stopped = append(stopped, unit)
			}
			// The clusters' files are read once their units stopped, and
			// kept in an archive before apt purges anything.
			for _, cluster := range pgDrop {
				archive, err := ops.preparePGClusterRemoval(cluster)
				if err != nil {
					discardArchives()
					refusal := &packageRemovalRefusal{
						Code:      errCodeRemovalArchiveFailed,
						Message:   fmt.Sprintf("cluster %s could not be archived before its removal (%v); nothing was removed", pgClusterRef(cluster.Version, cluster.Name), err),
						AfterStop: true,
					}
					if restartErr := restartStopped(); restartErr != nil {
						refusal.RestartFailed = restartErr.Error()
						refusal.Message += fmt.Sprintf("; the services stopped for it could not be started again (%v): start them in Components", restartErr)
					} else {
						refusal.Message += "; the services stopped for it were started again"
					}
					return refusal
				}
				if archive != "" {
					pgArchives = append(pgArchives, archive)
				}
			}
			// The owner's files where the purge reaches are kept aside.
			if purges {
				// A package taken along on the owner's confirmation is
				// purged too: its changed configuration files are copied
				// first like the component's own (bsd-mailx: /etc/mail.rc).
				keep, err := ops.keepOwnerFiles(svc.ID, append(append([]string{}, work.request.Packages...), work.request.Confirmed...), keepUnits)
				if err != nil {
					discardArchives()
					refusal := &packageRemovalRefusal{
						Code:      errCodeRemovalArchiveFailed,
						Message:   fmt.Sprintf("your own files next to %s could not be kept aside before the purge (%v); nothing was removed", svc.Name, err),
						AfterStop: true,
					}
					if restartErr := restartStopped(); restartErr != nil {
						refusal.RestartFailed = restartErr.Error()
						refusal.Message += fmt.Sprintf("; the services stopped for it could not be started again (%v): start them in Components", restartErr)
					} else {
						refusal.Message += "; the services stopped for it were started again"
					}
					return refusal
				}
				ownerKeep = keep
			}
			return nil
		},
		restart: func() error {
			discardArchives()
			return restartStopped()
		},
	})
	mutationApplied := len(stopped) > 0
	if disableErr != nil {
		failUninstallDisable(resp, disableFailedUnit, disableErr)
		return nil
	}
	if err != nil {
		var refusal *packageRemovalRefusal
		if errors.As(err, &refusal) {
			resp.Error = refusal.Message
			resp.ErrorCode = refusal.Code
			resp.Collateral = refusal.Collateral
			resp.RefusalDetails = refusal.Details
			// Refused after the stop: the host changed only if the stopped
			// services could not be started again.
			changed := refusal.AfterStop && refusal.RestartFailed != ""
			resp.PartialSuccess = changed
			resp.MutationApplied = changed
			return nil
		}
		failUninstallRemoval(resp, err, mutationApplied)
		if ownerKeep != nil {
			if detail := ownerKeep.finish(false).detail(); detail != "" {
				resp.Error += "; " + detail
			}
		}
		if len(pgArchives) > 0 {
			resp.Error += fmt.Sprintf("; the PostgreSQL clusters' files were archived first in %s", strings.Join(pgArchives, ", "))
		}
		return nil
	}

	removed := plan.Remove
	if len(removed) == 0 {
		removed = work.request.Packages
	}
	resp.Removed = true
	resp.RemovedPackages = append([]string{}, removed...)
	resp.Detail = fmt.Sprintf("removed %s", strings.Join(removed, ", "))
	if len(work.request.Confirmed) > 0 {
		resp.RemovedWithConfirmation = append([]string{}, work.request.Confirmed...)
		resp.Detail += fmt.Sprintf("; %s went with it on the owner's confirmation", strings.Join(work.request.Confirmed, ", "))
	}
	if ownerKeep != nil {
		outcome := ownerKeep.finish(true)
		resp.OwnerFilesKept = append(append([]string{}, outcome.Restored...), outcome.InPlace...)
		resp.OwnerFilesCopied = append(append([]string{}, outcome.Copied...), outcome.Changed...)
		resp.OwnerFilesCopyDir = outcome.CopyDir
		if detail := outcome.detail(); detail != "" {
			resp.Detail += "; " + detail
		}
	}
	// The clusters' own files go after their packages (alpha.130): nothing
	// of the removed major stays to claim its port or to be edited.
	for _, cluster := range pgDrop {
		ref := pgClusterRef(cluster.Version, cluster.Name)
		files, err := ops.removePGClusterFiles(cluster)
		resp.PostgreSQLClustersRemoved = append(resp.PostgreSQLClustersRemoved, ref)
		if err != nil {
			resp.Detail += fmt.Sprintf("; cluster %s was not removed completely (%v; removed: %s): remove the rest on the server", ref, err, strings.Join(files, ", "))
		}
	}
	if len(pgDrop) > 0 {
		refs := append([]string{}, resp.PostgreSQLClustersRemoved...)
		resp.Detail += "; removed PostgreSQL cluster " + strings.Join(refs, ", ")
	}
	if len(pgArchives) > 0 {
		resp.PostgreSQLArchives = append([]string{}, pgArchives...)
		resp.Detail += "; their files were kept first in " + strings.Join(pgArchives, ", ")
	}
	if pgClustersGo && req.Package == "" {
		for _, note := range pgWholeRemovalFinish(ops.context()) {
			resp.Detail += "; " + note
		}
	}
	return nil
}

// serviceInstalled reports whether a catalogue service is present: by its
// systemd unit when it has one, by its package otherwise (daemonless tools
// like phpMyAdmin are files, not units).
// serviceInstalled, bir katalog servisinin var olup olmadığını bildirir:
// unit'i varsa unit'inden, yoksa paketinden (phpMyAdmin gibi daemon'suz
// araçlar unit değil dosyadır).
func (a *Agent) serviceInstalled(svc *core.ManagedService) bool {
	profile, err := detectHostPlatform()
	return err == nil && a.serviceInstalledWithProfile(svc, profile)
}

func (a *Agent) serviceInstalledWithProfile(svc *core.ManagedService, profile hostplatform.Profile) bool {
	// Roundcube is a tarball tree, not a unit or a package (D-004): presence
	// is the tree on disk, the same way Node's is. Without this it has no
	// SystemNames and no Packages, so the loops below both say "not
	// installed" even right after a successful install.
	// Roundcube bir tarball ağacıdır, unit ya da paket değil (D-004): varlık
	// diskteki ağaçtır, Node'unki gibi. Bu olmadan SystemNames'i de Packages'ı
	// da yoktur; aşağıdaki iki döngü de başarılı bir kurulumdan hemen sonra
	// bile "kurulu değil" der.
	if svc.ID == "roundcube" {
		return roundcubeInstalled()
	}
	// Slice S3: a program the panel carries is installed when the Agent's
	// own record says so. This best-effort reading feeds requirement and
	// conflict decisions only (nothing requires the database tool); an
	// unreadable record reads "not installed" here, as in the strict scans
	// (fix round 1 of S3, decision 3).
	if svc.Carried() {
		installed, err := carriedInstalled(svc.ID)
		return err == nil && installed
	}
	// D-055 slice S2: Exim on Debian and Ubuntu is the chooser's answer
	// (its daemon package's state and its program), never the exim4.service
	// systemd generates from the init script a plain remove leaves behind.
	// Fix round 1 (M1, S2): a state the chooser cannot tell, or a package
	// read that failed, keeps the unit's answer (the seat and the install
	// preview read what the server had before this slice).
	if eximRecognisedByPackage(svc, string(profile.PackageManager)) {
		reading, err := a.smtpServerOnHost(profile)
		return eximInstalledOr(reading, err, func() bool { return a.firstPresentUnitWithProfile(svc, profile) != "" })
	}
	if len(svc.SystemNames) > 0 {
		return a.firstPresentUnitWithProfile(svc, profile) != ""
	}
	for _, pkg := range svc.Packages[string(profile.PackageManager)] {
		if packageInstalledForProfile(profile, pkg) {
			return true
		}
	}
	return false
}

// installedServiceSet is the catalogue-wide installed map, for requirement
// and conflict decisions.
// installedServiceSet, gereksinim ve çakışma kararları için katalog çapında
// kurulu haritasıdır.
func (a *Agent) installedServiceSet() map[string]bool {
	profile, err := detectHostPlatform()
	if err != nil {
		return map[string]bool{}
	}
	return a.installedServiceSetWithProfile(profile)
}

func (a *Agent) installedServiceSetWithProfile(profile hostplatform.Profile) map[string]bool {
	set := map[string]bool{}
	for i := range core.ManagedServices {
		if a.serviceInstalledWithProfile(&core.ManagedServices[i], profile) {
			set[core.ManagedServices[i].ID] = true
		}
	}
	return set
}

// firstPresentUnit returns the first of a service's candidate systemd unit
// names that the system recognises, or "" if none is installed.
// firstPresentUnit, bir servisin aday systemd unit adlarından sistemin
// tanıdığı ilkini döndürür, hiçbiri kurulu değilse "".
// unitsMatching returns the installed unit names matching a catalogue pattern,
// newest version first. Listing the unit files and filtering here is what keeps
// versioned runtimes out of the catalogue's hardcoded name list — the panel
// learns which PHP versions exist from the machine, not from this file.
// unitsMatching, bir katalog desenine uyan kurulu unit adlarını en yeni sürüm
// başta döndürür. Unit dosyalarını listeleyip burada süzmek, sürümlü
// runtime'ları katalogdaki elle yazılmış ad listesinden kurtaran şeydir —
// panel hangi PHP sürümlerinin var olduğunu bu dosyadan değil makineden öğrenir.
func unitsMatching(pattern string) []string {
	profile, err := verifiedHostProfileForAnyFamily()
	if err != nil {
		return nil
	}
	systemctl, err := executableForProfile(profile, string(profile.PackageManager), "systemctl")
	if err != nil {
		return nil
	}
	return unitsMatchingWithExecutable(systemctl, pattern)
}

func unitsMatchingWithExecutable(systemctl, pattern string) []string {
	if pattern == "" {
		return nil
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	out, err := serviceMutationCommand(context.Background(), systemctl, "list-unit-files", "--type=service", "--no-legend", "--no-pager").Output()
	if err != nil {
		return nil
	}
	// Loaded template instances (postgresql@17-main) appear only in list-units.
	loaded, _ := serviceMutationCommand(context.Background(), systemctl, "list-units", "--all", "--type=service", "--no-legend", "--no-pager", "--plain").Output()
	units := unitNamesMatching(re, string(out), string(loaded))
	sort.Slice(units, func(i, j int) bool {
		ai, an := versionOf(units[i])
		bi, bn := versionOf(units[j])
		if ai != bi {
			return ai > bi
		}
		return an > bn
	})
	return units
}

func (a *Agent) firstPresentUnit(svc *core.ManagedService) string {
	profile, err := verifiedHostProfileForAnyFamily()
	if err != nil {
		return ""
	}
	return a.firstPresentUnitWithProfile(svc, profile)
}

func (a *Agent) firstPresentUnitWithProfile(svc *core.ManagedService, profile hostplatform.Profile) string {
	systemctl, err := executableForProfile(profile, string(profile.PackageManager), "systemctl")
	if err != nil {
		return ""
	}
	return a.firstPresentUnitWithExecutable(svc, systemctl)
}

// unitFileLookupName: instances of template units ("wg-quick@wg0") never appear
// in list-unit-files, so their template ("wg-quick@") is looked up instead.
// Şablon unit örnekleri ("wg-quick@wg0") list-unit-files'ta hiç görünmez —
// onun yerine şablonu ("wg-quick@") aranır.
func unitFileLookupName(unit string) string {
	if at := strings.IndexByte(unit, '@'); at >= 0 {
		return unit[:at+1]
	}
	return unit
}

// unitFilesListedWithExecutable asks once for all of a component's unit names:
// systemd reads every unit file for each question, seconds on a slow server.
func unitFilesListedWithExecutable(systemctl string, units []string) map[string]bool {
	listed := map[string]bool{}
	if len(units) == 0 {
		return listed
	}
	args := []string{"list-unit-files"}
	for _, unit := range units {
		args = append(args, unitFileLookupName(unit)+".service")
	}
	out, err := serviceMutationCommand(context.Background(), systemctl, append(args, "--no-legend")...).Output()
	if err != nil {
		return listed
	}
	for _, line := range strings.Split(string(out), "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			listed[strings.TrimSuffix(fields[0], ".service")] = true
		}
	}
	return listed
}

func (a *Agent) firstPresentUnitWithExecutable(svc *core.ManagedService, systemctl string) string {
	// Pattern matches are consulted after the explicit names but count just as
	// much: with only php8.3-fpm installed there is no plain `php-fpm` unit, and
	// without this the runtime would read as not installed at all.
	// Desen eşleşmeleri açık adlardan sonra bakılır ama aynı ölçüde geçerlidir:
	// yalnız php8.3-fpm kuruluyken düz bir `php-fpm` unit'i yoktur ve bu olmadan
	// runtime hiç kurulu değilmiş gibi okunurdu.
	listed := unitFilesListedWithExecutable(systemctl, svc.SystemNames)
	for _, unit := range svc.SystemNames {
		if listed[unitFileLookupName(unit)] {
			// A unit name that is an ALIAS of some other component's unit does
			// not prove this component is installed. Arch's valkey package
			// ships /usr/lib/systemd/system/redis.service as a symlink to
			// valkey.service (it declares Provides: redis), so installing
			// Valkey made the panel report "Redis: installed, dead" — a
			// component that was never installed, wearing someone else's name.
			// Ask systemd for the canonical name instead of trusting the link.
			// Başka bir bileşenin unit'ine TAKMA AD olan bir unit adı, bu
			// bileşenin kurulu olduğunu kanıtlamaz. Arch'ın valkey paketi
			// /usr/lib/systemd/system/redis.service'i valkey.service'e sembolik
			// bağ olarak koyar (Provides: redis der); bu yüzden Valkey kurmak
			// paneli "Redis: kurulu, ölü" demeye itiyordu — hiç kurulmamış bir
			// bileşen, başkasının adını taşıyarak. Bağa güvenmek yerine asıl
			// adı systemd'ye sor.
			if !unitProvesInstalled(unit, unitCanonicalNameWithExecutable(systemctl, unit), svc.SystemNames) {
				continue
			}
			return unit
		}
	}
	if units := unitsMatchingWithExecutable(systemctl, svc.SystemNamePattern); len(units) > 0 {
		return units[0] // newest version present
	}
	return ""
}
