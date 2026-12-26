package main

import (
	"context"
	"os"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/transport"
)

// 25 December 2026: on a slow server the package manager's simulation behind
// the setup review took 20 to 60 s, the review gave up at 20 s every time and
// setup could not start. A simulation that needs 60 s, even one for every
// request of the plan, is now waited for; one that hangs still ends.
func TestServerSetupReviewWaitsForASimulationThatNeedsSixtySeconds(t *testing.T) {
	f, _ := setupOperationFixture(t)
	const needs = 60 * time.Second
	asked := 0
	f.panel.serverSetupInstallPreview = func(ctx context.Context, _ transport.ServiceInstallPreviewRequest) (transport.ServiceInstallPreviewResponse, error) {
		asked++
		deadline, bounded := ctx.Deadline()
		if !bounded {
			t.Fatal("a simulation that hangs would keep the review for ever")
		}
		if time.Until(deadline) < needs {
			return transport.ServiceInstallPreviewResponse{}, context.DeadlineExceeded
		}
		return transport.ServiceInstallPreviewResponse{State: "known"}, nil
	}
	var steps []serverSetupPlanStep
	for i := range core.ManagedServices {
		id := core.ManagedServices[i].ID
		if managedDNSEngineServiceID(id) {
			continue
		}
		steps = append(steps, serverSetupPlanStep{Kind: "service", Target: id})
		if len(steps) == maxInstallPreviewSteps+1 {
			break
		}
	}
	if updates, state, _ := f.panel.serverSetupPackageUpdates(context.Background(), steps); state != "known" || updates == nil || asked != 2 {
		t.Fatalf("the review gave up on a slow server: state %q after %d requests", state, asked)
	}
	// The Panel hears the Agent's own answer (at most 225 s there): neither
	// its call nor the start's fresh plan ends before it.
	const agentAnswersWithin = 225 * time.Second
	if serverSetupPackageUpdateBound <= agentAnswersWithin || agentRPCInstallPreviewTimeout <= agentAnswersWithin ||
		serverSetupStartLimit <= 2*agentAnswersWithin {
		t.Fatalf("bounds: review %s, call %s, start %s", serverSetupPackageUpdateBound, agentRPCInstallPreviewTimeout, serverSetupStartLimit)
	}
}

// The proof that a DNS installation was undone may take the Agent 45 s
// (dnsEngineRollbackEvidenceLimit) on a slow server; a Panel that hung up
// sooner kept the setup page paused after a clean rollback.
func TestServerSetupWaitsForTheRollbackProofOfASlowServer(t *testing.T) {
	limit, err := agentRPCTimeout("Agent.DNSEngineRollbackEvidenceV1")
	if err != nil || limit < 60*time.Second {
		t.Fatalf("limit=%v err=%v", limit, err)
	}
}

// A DNS step undone because an earlier package run had been cut off: the
// stopped run carries the one command, which the page turns into its sentence.
func TestServerSetupDNSRollbackNamesTheInterruptedPackageRun(t *testing.T) {
	agent := newDNSEngineTestAgent()
	agent.switchError = dnsEngineSwitchIncompleteNamedPrefix + hostcmd.PackageRepair{Interrupted: true, Reinstall: []string{"redis-server"}}.Sentence()
	agent.rollbackEvidenceOutcome = transport.DNSEngineRollbackSafe
	x := newSetupDNSOutcomeFixture(t, setupDNSTestDraft(), agent)
	x.poll(t)
	if x.execution.Status != "failed" || x.execution.Error == nil || x.execution.Error.Code != "server_setup_dns_rolled_back" ||
		x.execution.Error.Reason != "package_reinstall_required" ||
		x.execution.Error.RepairCommand != "sudo dpkg --configure -a; sudo apt-get install --reinstall redis-server" {
		t.Fatalf("the stopped run does not name the command: %+v %+v", x.execution, x.execution.Error)
	}
}

// One reading of the component list took 6 to 16 s on the slow server of 25
// December 2026; the list's limit and the limit of its longest question leave
// more than twice that, and the page waits longer than the list's limit.
func TestServerSetupComponentListWaitsForASlowServer(t *testing.T) {
	const measured = 16 * time.Second
	longest, err := agentRPCTimeout("Agent.InstalledServiceIDsStrict")
	if err != nil || serverSetupCatalogLimit < 2*measured || longest < serverSetupCatalogLimit {
		t.Fatalf("list %s, its longest question %s, %v", serverSetupCatalogLimit, longest, err)
	}
	page, err := os.ReadFile("../../web/src/components/ServerSetupComponents.tsx")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`const setupCatalogRequestLimit = (\d+);`).FindSubmatch(page)
	if match == nil {
		t.Fatal("the page's own limit was not found")
	}
	if ms, _ := strconv.Atoi(string(match[1])); time.Duration(ms)*time.Millisecond <= serverSetupCatalogLimit {
		t.Fatalf("the page gives up after %d ms, before the panel's answer", ms)
	}
}
