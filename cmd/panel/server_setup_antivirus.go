package main

import (
	"context"
	"log"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Setup and the antivirus (23 Dec 2026). A setup that prepares mail prepares
// the antivirus with it: chosen beforehand where the server has the memory
// (antivirusAdviceMemoryMB), offered unticked with the reason where it has
// not. Mail does not need it: an antivirus that could not be installed after
// mail never fails the setup, and the ready screen says so with the way to the
// mail page, which offers it again. Its first signatures are downloaded after
// the install, so the final check does not wait for it.
//
// Posta kuran kurulum antivirüsü de hazırlar: bellek yeterliyse önceden seçili,
// değilse nedeniyle önerilir. Kurulamazsa kurulum başarısız sayılmaz.

const serverSetupAdviceAntivirusMemory = "antivirus_low_memory"

// serverSetupAntivirusOutcome is on the step only when the antivirus was not
// connected to mail.
type serverSetupAntivirusOutcome struct {
	State string `json:"state"` // "failed"
	Code  string `json:"code,omitempty"`
}

// serverSetupAntivirusStep: the antivirus of a setup that has mail.
func serverSetupAntivirusStep(draft serverSetupDraft, kind, target string) bool {
	return kind == "service" && core.FillsSeat(target, core.SeatAntivirus) && serverSetupHasSMTPServer(draft)
}

// serverSetupAntivirusSoft records an antivirus step's failure as its outcome.
func serverSetupAntivirusSoft(draft serverSetupDraft, step *serverSetupExecutionStep, cause error) bool {
	if !serverSetupAntivirusStep(draft, step.Kind, step.Target) {
		return false
	}
	step.Antivirus = &serverSetupAntivirusOutcome{State: "failed"}
	if failure := serverSetupFailureForStep(*step, cause); failure != nil {
		step.Antivirus.Code = failure.Code
	}
	log.Printf("server setup step %s: %s was not installed and connected to mail: %v; mail works without it and setup continues", step.ID, step.Target, cause)
	return true
}

// serverSetupCatalogAntivirus puts the antivirus into the mail preset, or says
// on its row why it is not chosen beforehand. Unread memory chooses nothing.
func serverSetupCatalogAntivirus(catalog *serverSetupComponentCatalog, memoryMB int) {
	for index := range catalog.Components {
		row := &catalog.Components[index]
		if !core.FillsSeat(row.ID, core.SeatAntivirus) || row.Wizard != "choice" || !row.Supported {
			continue
		}
		if antivirusMemoryLow(memoryMB) {
			if !row.Installed {
				row.Advice = serverSetupAdviceAntivirusMemory
			}
		} else if memoryMB > 0 {
			catalog.Presets["web_mail"] = append(catalog.Presets["web_mail"], row.ID)
		}
		return
	}
}

// serverSetupDraftWithAntivirus adds the antivirus to a draft mail was just
// added to from Components, by the same rule as the wizard's.
func (p *Panel) serverSetupDraftWithAntivirus(ctx context.Context, draft serverSetupDraft) serverSetupDraft {
	memory := hostMemoryMB()
	if draft.Customization == nil || memory <= 0 || antivirusMemoryLow(memory) {
		return draft
	}
	antivirus := core.GetManagedServiceByID("clamav")
	if _, reason := core.ManagedServiceInstallBlockForHost(antivirus, p.managedServiceHostProfile()); reason != "" {
		return draft
	}
	var installed []string
	if err := p.callAgentContext(ctx, "Agent.InstalledServiceIDsStrict", &transport.Empty{}, &installed); err != nil {
		return draft
	}
	present := map[string]bool{}
	for _, id := range append(installed, draft.Customization.Components...) {
		present[id] = true
	}
	if present[antivirus.ID] || core.SeatTakenBy(antivirus, present) != "" {
		return draft
	}
	customization := *draft.Customization
	customization.Components = append(append([]string{}, customization.Components...), antivirus.ID)
	draft.Customization = &customization
	return draft
}
