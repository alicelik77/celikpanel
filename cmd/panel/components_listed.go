package main

import (
	"context"

	"github.com/alicelik/celikpanel/internal/core"
)

// D-055 (owner's decision of 19 December 2026): a program listed in
// Components, or in the first setup's list of components, can be installed
// from the panel; only a real conflict closes a row. Until a program can be
// installed on this server, its row is shown only when it is known to be
// installed.
// This file is the one place that decides it, for both lists.
//
// D-055 (sahibin 19 Aralık 2026 kararı): Bileşenler'de ya da ilk kurulumun
// bileşen listesinde görünen program panelden kurulabilir; satırı yalnız
// gerçek bir çakışma kapatır. Bu sunucuda kurulamayan program, yalnız kurulu
// olduğu biliniyorsa listelenir. İki liste için de karar yalnız burada verilir.

// componentClosedHere reports whether the panel cannot install a catalogue
// component on this server for a reason that belongs to the catalogue or the
// system: the row's own closure, the package family, no package mapping. A
// platform that has not been verified yet is not such a reason, because
// nothing is known about the system then; only the row's own closure, which
// needs no host, still counts. A conflict or a missing requirement is never a
// reason here: those rows stay and say what is in the way.
// Panel bu bileşeni bu sunucuda kurabilir mi? Yalnız katalogun ya da sistemin
// nedeni sayılır; doğrulanmamış platform ve çakışma sayılmaz.
func componentClosedHere(managed *core.ManagedService, host core.ManagedServiceHostProfile) bool {
	if managed == nil {
		return false
	}
	kind, reason := core.ManagedServiceInstallBlockForHost(managed, host)
	if reason == "" {
		return false
	}
	return host.PackageFamily != "" || kind == core.ManagedServiceInstallBlockIntegration
}

// componentLeftOut is the rule itself: a row the panel cannot install here is
// left out unless the program is known to be installed. Before the server
// was looked at, such a row is left out too, and it appears after the first
// look if the program is there; otherwise Apache, Exim and the PHP database
// tools would show as "not checked" and then vanish on almost every server.
// A row that can be installed keeps its unknown state, and the database tool
// that comes with the panel (its states are its own, D-050) always stays.
// Kural: burada kurulamıyor ve kurulu olduğu bilinmiyor → satır gösterilmez
// (henüz bakılmamış sunucuda da).
func componentLeftOut(managed *core.ManagedService, knownInstalled bool, host core.ManagedServiceHostProfile) bool {
	return managed != nil && managed.ID != core.DBManagerServiceID && !knownInstalled && componentClosedHere(managed, host)
}

// unmanagedComponentView marks an installed program the panel does not manage
// (Exim that came with the distribution, an Apache the server's owner
// installed). Blocks are the listed components that cannot be installed
// while it is there (Postfix beside Exim). Removal stays the server owner's
// own action on the row (D-022); nothing is removed by this.
// Panelin yönetmediği kurulu program ve o kuruluyken kurulamayanlar.
type unmanagedComponentView struct {
	Blocks []string `json:"blocks"`
}

// componentManagedWhenInstalled: the PHP database tools are closed for new
// installs only; an installed copy stays manageable and keeps its removal
// offer exactly as before (D-050, slice S4).
// PHP veritabanı araçlarının kurulu kopyası yönetilmeye devam eder.
func componentManagedWhenInstalled(managed *core.ManagedService) bool {
	return managed.InstallDisabledReason == core.PHPDBToolReplacedReason
}

// leaveOutWhatCannotBeInstalled applies the rule to the Components answer,
// after the mail profiles, the ready bundles and the database tool's entry
// were derived from the whole catalogue. A component one of those names
// stays, so every part of the answer still names only rows it carries; on
// Debian, Ubuntu and Arch every component they name can be installed, so
// this keeps rows only on a preview family such as dnf, where they keep
// their "not offered" line.
// Kural, posta kurulumları, hazır paketler ve veritabanı aracının kaydı
// bütün katalogdan türetildikten sonra uygulanır; onların adını verdiği
// bileşen kalır.
func (payload *managedServicesPayload) leaveOutWhatCannotBeInstalled(host core.ManagedServiceHostProfile) {
	named := map[string]bool{}
	for _, profile := range payload.Profiles {
		for _, id := range profile.Services {
			named[id] = true
		}
	}
	for _, bundle := range payload.Bundles {
		for _, id := range bundle.Components {
			named[id] = true
		}
		for _, id := range bundle.MissingComponents {
			named[id] = true
		}
	}
	listed := make([]ManagedServiceResponse, 0, len(payload.Services))
	for _, service := range payload.Services {
		managed := core.GetManagedServiceByID(service.ID)
		if !named[service.ID] && componentLeftOut(managed, service.Installed(), host) {
			continue
		}
		service.Unmanaged = nil
		if service.Installed() && managed != nil && managed.ID != core.DBManagerServiceID &&
			!componentManagedWhenInstalled(managed) && componentClosedHere(managed, host) {
			service.Unmanaged = &unmanagedComponentView{Blocks: []string{}}
		}
		listed = append(listed, service)
	}
	for i := range listed {
		if listed[i].Unmanaged == nil {
			continue
		}
		for _, other := range listed {
			if other.ID != listed[i].ID && other.IsInstalled != nil && !*other.IsInstalled && other.ConflictWith == listed[i].Name {
				listed[i].Unmanaged.Blocks = append(listed[i].Unmanaged.Blocks, other.ID)
			}
		}
	}
	payload.Services = listed
}

// componentsAnswer finishes what both Components endpoints send: the
// database tool's entry, then the rule above. Only the answer is filtered;
// every other reader of the catalogue view (removal plans, monitoring, the
// mail profiles) keeps the whole catalogue.
// Bileşenler yanıtının son adımı; yalnız yanıt süzülür.
func (p *Panel) componentsAnswer(ctx context.Context, payload *managedServicesPayload, host core.ManagedServiceHostProfile) {
	payload.Services = p.dbmDecorateServices(ctx, payload.Services)
	payload.leaveOutWhatCannotBeInstalled(host)
}
