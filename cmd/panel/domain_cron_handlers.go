package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/repositories"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Cron Jobs API Handlers

func (p *Panel) handleDomainCronJobs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Extract domain ID from URL
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	domainID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		http.Error(w, "Invalid domain ID", http.StatusBadRequest)
		return
	}

	// Get domain name for username
	domainRepo := repositories.NewPostgresDomainRepository(p.db.GetDB())
	domains, err := domainRepo.List(context.Background())
	if err != nil {
		http.Error(w, "Failed to get domains", http.StatusInternalServerError)
		return
	}

	var domain *core.Domain
	for i := range domains {
		if domains[i].ID == domainID {
			domain = domains[i]
			break
		}
	}

	if domain == nil {
		http.Error(w, "Domain not found", http.StatusNotFound)
		return
	}

	// The tenant identity travels, not a username. Cron runs as the site's own
	// system user — the identity that owns the site files, so a job can read and
	// write them (Plesk/cPanel do the same) — but WHICH user that is must be
	// re-derived and proven by the agent, not asserted here. SiteUsername is not
	// injective, so a username alone cannot say which tenant it means.
	// Kullanıcı adı değil kiracı kimliği yolculuk eder. Cron, sitenin kendi
	// sistem kullanıcısı olarak çalışır — site dosyalarının sahibi olan kimlik,
	// böylece bir iş onları okuyup yazabilir — ama bunun HANGİ kullanıcı olduğu
	// burada iddia edilmez, agent tarafından yeniden türetilip kanıtlanır.
	// SiteUsername tek yönlü değildir; tek başına bir kullanıcı adı hangi
	// kiracıyı kastettiğini söyleyemez.
	// S4 R2b: the site and its slice travel too; the Agent decides from its
	// own files whether the site's tasks run as timers or in cron.
	tenant := p.cronTenantFor(r.Context(), domain.SubscriptionID, domain.ID, domain.Name)

	switch r.Method {
	case "GET":
		p.handleListCronJobs(w, r, tenant)
	case "POST":
		if r.URL.Query().Get("keep") != "" {
			p.handleKeepCronLine(w, r, tenant)
			return
		}
		p.handleAddCronJob(w, r, tenant)
	case "PUT":
		p.handleUpdateCronJob(w, r, tenant)
	case "DELETE":
		p.handleDeleteCronJob(w, r, tenant)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (p *Panel) handleListCronJobs(w http.ResponseWriter, r *http.Request, tenant transport.CronTenant) {
	var resp transport.ListCronJobsResponse

	err := p.callAgent("Agent.ListCronJobs", &transport.ListCronJobsRequest{CronTenant: tenant}, &resp)
	if err != nil {
		writeCronAgentError(w, err, cronReasonRead)
		return
	}
	// The list and the version of the crontab it was read from travel
	// together; every change carries that version back.
	// Liste ile okunduğu crontab'ın sürümü birlikte gider.
	if resp.Jobs == nil {
		resp.Jobs = []transport.CronJob{}
	}
	// S4 R1: this site's lines not made in CelikPanel, for the
	// administrator's Problems now; a removal clears it here.
	p.noteSiteCrontabOutside(context.Background(), tenant.DomainID, resp.OutsideLines)
	// S4 R2b: a crontab that came back for a moved site is the server
	// owner's; only the administrator reads its lines (a customer cannot act
	// on it).
	if caller := currentCaller(r); caller == nil || !caller.hasAccountRole(roleAdmin) {
		resp.Reappeared = nil
		resp.LeftUnits = nil
		// The shell names the task's script on the server in front of its
		// own errors ("/etc/celikpanel-cron/3.d/1.sh: 1: ..."). The screen
		// already read such lines without it; the answer itself now carries
		// no server path for a customer or a reseller (lab of 15 December
		// 2026). The administrator's answer keeps the line as written: the
		// script is where the administrator reads what ran.
		for i := range resp.Jobs {
			if run := resp.Jobs[i].Run; run != nil {
				run.Output = taskOutputWithoutScriptPath(run.Output)
			}
		}
	}

	json.NewEncoder(w).Encode(resp)
}

// requireCronVersion refuses a change that does not say which crontab it was
// built from, before the Agent is asked. The Agent refuses it too.
// requireCronVersion, hangi crontab'dan kurulduğunu söylemeyen değişikliği
// Agent'a sormadan reddeder. Agent da reddeder.
func requireCronVersion(w http.ResponseWriter, version string) bool {
	if version == "" {
		writeSettingsVersionRequired(w, settingsResourceScheduledTasks)
		return false
	}
	return true
}

func (p *Panel) handleAddCronJob(w http.ResponseWriter, r *http.Request, tenant transport.CronTenant) {
	var req struct {
		Schedule string `json:"schedule"`
		Command  string `json:"command"`
		Comment  string `json:"comment,omitempty"`
		Version  string `json:"version"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	// alpha.150 lab W2: one line per task, refused with words.
	if refuseCronLineBreak(w, req.Schedule, req.Command, req.Comment) {
		return
	}
	// alpha.164: a time the screen cannot run and an empty command, in words.
	if refuseCronScheduleOrCommand(w, req.Schedule, req.Command) {
		return
	}
	if !requireCronVersion(w, req.Version) {
		return
	}
	// alpha.128 (G5): the site's task count and the fewest minutes between
	// two runs, within its limits.
	if p.refuseCronLimits(r.Context(), w, r, tenant, req.Schedule, "", true) {
		return
	}

	var success bool
	err := p.callAgentContext(r.Context(), "Agent.AddCronJob", &transport.AddCronJobRequest{
		CronTenant: tenant,
		Schedule:   req.Schedule,
		Command:    req.Command,
		Comment:    req.Comment,
		Version:    req.Version,
	}, &success)

	if err != nil {
		writeCronAgentError(w, err, cronReasonWrite)
		return
	}
	if !success {
		writeAgentError(w, nil, "cron job creation was not completed")
		return
	}

	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func (p *Panel) handleUpdateCronJob(w http.ResponseWriter, r *http.Request, tenant transport.CronTenant) {
	var req struct {
		ID       string `json:"id"`
		Schedule string `json:"schedule"`
		Command  string `json:"command"`
		Enabled  bool   `json:"enabled"`
		Comment  string `json:"comment,omitempty"`
		Version  string `json:"version"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if refuseCronLineBreak(w, req.Schedule, req.Command, req.Comment) {
		return
	}
	// alpha.164: as for a new task.
	if refuseCronScheduleOrCommand(w, req.Schedule, req.Command) {
		return
	}
	if !requireCronVersion(w, req.Version) {
		return
	}
	// alpha.128 (G5): a changed schedule keeps within the site's limit; a
	// task whose schedule is kept is not held by a newer limit (P5).
	if p.refuseCronLimits(r.Context(), w, r, tenant, req.Schedule, req.ID, false) {
		return
	}

	var success bool
	err := p.callAgentContext(r.Context(), "Agent.UpdateCronJob", &transport.UpdateCronJobRequest{
		CronTenant: tenant,
		ID:         req.ID,
		Schedule:   req.Schedule,
		Command:    req.Command,
		Enabled:    req.Enabled,
		Comment:    req.Comment,
		Version:    req.Version,
	}, &success)

	if err != nil {
		writeCronAgentError(w, err, cronReasonWrite)
		return
	}
	if !success {
		writeAgentError(w, nil, "cron job update was not completed")
		return
	}

	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

func (p *Panel) handleDeleteCronJob(w http.ResponseWriter, r *http.Request, tenant transport.CronTenant) {
	jobID := r.URL.Query().Get("id")
	if jobID == "" {
		http.Error(w, "Job ID required", http.StatusBadRequest)
		return
	}
	version := r.URL.Query().Get("version")
	if !requireCronVersion(w, version) {
		return
	}

	var success bool
	err := p.callAgentContext(r.Context(), "Agent.DeleteCronJob", &transport.DeleteCronJobRequest{
		CronTenant: tenant,
		ID:         jobID,
		Version:    version,
	}, &success)

	if err != nil {
		writeCronAgentError(w, err, cronReasonWrite)
		return
	}
	if !success {
		writeAgentError(w, nil, "cron job deletion was not completed")
		return
	}

	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}

// handleKeepCronLine is the administrator's Keep on a line not made in
// CelikPanel (S4 R1 fix round): POST ?keep=<id>&version=<version>. The
// server owner's own lines (@reboot, MAILTO=, PATH= and the like) then stop
// being a warning. A customer may only delete such a line: the site's own
// code may have planted it. Audited.
// Yöneticinin "Kalsın"ı; müşteri yalnız silebilir.
func (p *Panel) handleKeepCronLine(w http.ResponseWriter, r *http.Request, tenant transport.CronTenant) {
	caller := currentCaller(r)
	if caller == nil || !caller.hasAccountRole(roleAdmin) {
		writeClientError(w, http.StatusForbidden, "only the administrator keeps a line not made in CelikPanel")
		return
	}
	id := r.URL.Query().Get("keep")
	version := r.URL.Query().Get("version")
	if !requireCronVersion(w, version) {
		return
	}
	var success bool
	err := p.callAgentContext(r.Context(), "Agent.KeepCronLineV1", &transport.KeepCronLineRequest{
		CronTenant: tenant,
		ID:         id,
		Version:    version,
	}, &success)
	details := map[string]any{"domain": tenant.Domain, "line": id}
	if err != nil {
		p.auditDetailed(r, "cron.line.keep.failed", "domain", tenant.DomainID, details)
		writeCronAgentError(w, err, cronReasonWrite)
		return
	}
	if !success {
		writeAgentError(w, nil, "keeping the line was not completed")
		return
	}
	p.auditDetailed(r, "cron.line.keep", "domain", tenant.DomainID, details)
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}
