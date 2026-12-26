package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Batch 6b cell c6: apt-get failed with dpkg's own reason and the Panel and
// the ledger job said only that the switch did not complete. The Agent now
// sends an operator sentence behind a fixed prefix; the Panel records exactly
// that sentence in the ledger job and returns it as the refusal's detail.
// Unknown agent text is still omitted.
func TestDNSEngineAgentNamedRejectionReachesLedgerAndResponse(t *testing.T) {
	sentence := "The server's package manager did not install bind9 (exit status 100). " +
		"The server owner fixes the problem it names on the server, then starts the same change again. " +
		"Package manager: dpkg: unknown system group 'bind' in statoverride file; the system group got removed"
	classified := newDNSEngineAgentRejectedError(dnsEngineSwitchIncompleteNamedPrefix + sentence + "\n")
	if classified.diagnosticCode != "backend_switch_failed_named" ||
		classified.hostSentence != sentence {
		t.Fatalf("named rejection classified as %+v", classified)
	}
	if empty := newDNSEngineAgentRejectedError(dnsEngineSwitchIncompleteNamedPrefix + "  \n"); empty.hostSentence != "" ||
		empty.diagnosticCode != "unclassified_detail_omitted" {
		t.Fatalf("empty named rejection = %+v", empty)
	}

	panel := newDNSPanelForTest(t)
	setDNSIdentityForTest(t, panel, "standalone")
	agent := newDNSEngineTestAgent()
	agent.switchError = dnsEngineSwitchIncompleteNamedPrefix + sentence
	attachDNSEngineTestAgent(t, panel, agent)
	preview, recorder := requestDNSEnginePreview(t, panel, transport.DNSEngineBIND, nil, 0)
	if recorder.Code != http.StatusOK || len(preview.Blockers) != 0 {
		t.Fatalf("preview status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	requestID := strings.Repeat("c", 32)
	commit := commitDNSEngineSwitch(
		t, panel, requestID, transport.DNSEngineBIND, nil, 0, preview.PreviewToken, false,
	)
	var body apiErrorBody
	if commit.Code != http.StatusConflict ||
		json.Unmarshal(commit.Body.Bytes(), &body) != nil ||
		body.Code != errCodeDNSEngineChangeNotCommitted ||
		len(body.Details) != 1 || body.Details[0] != sentence ||
		!strings.HasSuffix(body.Error, sentence) ||
		body.PartialSuccess || body.MutationApplied {
		t.Fatalf("named rejection status=%d body=%s", commit.Code, commit.Body.String())
	}
	agent.durableMutationRPCFixture.mu.Lock()
	job := agent.durableMutationRPCFixture.jobs[requestID]
	agent.durableMutationRPCFixture.mu.Unlock()
	if job == nil || job.Status != agentMutationFailed ||
		job.ErrorCode != errCodeServiceOperationFailed || job.ErrorMessage != sentence {
		t.Fatalf("ledger job did not record the operator sentence: %+v", job)
	}
}

// pdnsSideFileSentenceWire is the Agent's sentence as it travels; the Agent's
// test (cmd/agent dns_engine_pdns_journal_mode_test.go) pins the same text.
const pdnsSideFileSentenceWire = "PowerDNS's database has SQLite side files beside it (pdns.sqlite3-wal, -shm or -journal) from an unfinished write, so CelikPanel cannot prove its zones; nothing was changed and PowerDNS keeps answering. The server owner restarts PowerDNS on the server (sudo systemctl restart pdns), checks that only pdns.sqlite3 is left in /var/lib/powerdns, then starts the same change again."

// Lab of 17 Dec 2026: a PowerDNS database with SQLite side files stops the
// switch. The screen shows that refusal in the reader's language, so the
// response names it with a reason; other sentences carry none.
func TestDNSEngineSideFileRefusalCarriesItsReason(t *testing.T) {
	if dnsEnginePDNSDatabaseSideFileSentence != pdnsSideFileSentenceWire {
		t.Fatalf("panel sentence drifted from the Agent's wire text")
	}
	classified := newDNSEngineAgentRejectedError(dnsEngineSwitchIncompleteNamedPrefix + pdnsSideFileSentenceWire)
	if classified.hostSentence != pdnsSideFileSentenceWire ||
		classified.reason != dnsEngineReasonPDNSDatabaseSideFile {
		t.Fatalf("side-file refusal classified as %+v", classified)
	}
	if other := newDNSEngineAgentRejectedError(dnsEngineSwitchIncompleteNamedPrefix + "Something else happened."); other.reason != "" {
		t.Fatalf("other sentence got reason %q", other.reason)
	}

	panel := newDNSPanelForTest(t)
	setDNSIdentityForTest(t, panel, "standalone")
	agent := newDNSEngineTestAgent()
	agent.switchError = dnsEngineSwitchIncompleteNamedPrefix + pdnsSideFileSentenceWire
	attachDNSEngineTestAgent(t, panel, agent)
	preview, recorder := requestDNSEnginePreview(t, panel, transport.DNSEngineBIND, nil, 0)
	if recorder.Code != http.StatusOK || len(preview.Blockers) != 0 {
		t.Fatalf("preview status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	commit := commitDNSEngineSwitch(
		t, panel, strings.Repeat("d", 32), transport.DNSEngineBIND, nil, 0, preview.PreviewToken, false,
	)
	var body apiErrorBody
	if commit.Code != http.StatusConflict ||
		json.Unmarshal(commit.Body.Bytes(), &body) != nil ||
		body.Code != errCodeDNSEngineChangeNotCommitted ||
		body.Reason != dnsEngineReasonPDNSDatabaseSideFile ||
		len(body.Details) != 1 || body.Details[0] != pdnsSideFileSentenceWire {
		t.Fatalf("side-file refusal status=%d body=%s", commit.Code, commit.Body.String())
	}
}

// The Agent's two sentences for the same side files on a server whose PowerDNS
// settings the published alpha.170 wrote; the Agent's test (cmd/agent
// dns_pdns_alpha170_settings_test.go) pins the same text.
var pdnsEarlierSettingsWire = map[string]string{
	dnsEngineReasonPDNSEarlierSettingsRepair:   "PowerDNS's database has side files (pdns.sqlite3-wal, -shm or -journal), so CelikPanel cannot prove its zones; nothing was changed and PowerDNS keeps answering. Its settings on this server, written by an earlier CelikPanel release, keep those files while it runs. The server owner runs Components > PowerDNS > Run auto-repair, which rewrites them and restarts PowerDNS, then starts the change again.",
	dnsEngineReasonPDNSEarlierSettingsNoRepair: "PowerDNS's database has side files (pdns.sqlite3-wal, -shm or -journal), so CelikPanel cannot prove its zones; nothing was changed and PowerDNS keeps answering. Its settings on this server, written by an earlier CelikPanel release, keep those files while it runs. The switch to BIND or another DNS engine change is not possible on this server in this release; everything else keeps working.",
	// Lab of 17 Dec 2026: the refusal the owner met was "not committed ...
	// Refresh state"; a deleted zone's receipt no longer causes it, every
	// other authority outside the manifest names itself (cmd/agent
	// dns_engine_pdns_retired_receipt_test.go pins the same text).
	dnsEngineReasonPDNSOutsideManifest: "PowerDNS serves a zone, record or key that CelikPanel did not publish (for example one added on the server outside CelikPanel), so the switch would leave it behind; nothing was changed and PowerDNS keeps answering. The server owner adds that zone in CelikPanel or removes it from PowerDNS, then starts the change again.",
}

// Under alpha.170's settings the side-file refusal names a different next
// action; the screen shows each in the reader's language by its own reason.
func TestDNSEngineEarlierSettingsSideFileRefusalsCarryTheirReasons(t *testing.T) {
	if dnsEnginePDNSEarlierSettingsRepairSentence != pdnsEarlierSettingsWire[dnsEngineReasonPDNSEarlierSettingsRepair] ||
		dnsEnginePDNSEarlierSettingsNoRepairSentence != pdnsEarlierSettingsWire[dnsEngineReasonPDNSEarlierSettingsNoRepair] ||
		dnsEnginePDNSOutsideManifestSentence != pdnsEarlierSettingsWire[dnsEngineReasonPDNSOutsideManifest] {
		t.Fatal("panel sentences drifted from the Agent's wire text")
	}
	for reason, sentence := range pdnsEarlierSettingsWire {
		if boundedOperatorSentence(sentence) != sentence {
			t.Fatalf("%s: the sentence does not survive the panel's bound", reason)
		}
		classified := newDNSEngineAgentRejectedError(dnsEngineSwitchIncompleteNamedPrefix + sentence)
		if classified.hostSentence != sentence || classified.reason != reason {
			t.Fatalf("%s classified as %+v", reason, classified)
		}

		panel := newDNSPanelForTest(t)
		setDNSIdentityForTest(t, panel, "standalone")
		agent := newDNSEngineTestAgent()
		agent.switchError = dnsEngineSwitchIncompleteNamedPrefix + sentence
		attachDNSEngineTestAgent(t, panel, agent)
		preview, recorder := requestDNSEnginePreview(t, panel, transport.DNSEngineBIND, nil, 0)
		if recorder.Code != http.StatusOK || len(preview.Blockers) != 0 {
			t.Fatalf("preview status=%d body=%s", recorder.Code, recorder.Body.String())
		}
		commit := commitDNSEngineSwitch(
			t, panel, strings.Repeat("e", 32), transport.DNSEngineBIND, nil, 0, preview.PreviewToken, false,
		)
		var body apiErrorBody
		if commit.Code != http.StatusConflict ||
			json.Unmarshal(commit.Body.Bytes(), &body) != nil ||
			body.Code != errCodeDNSEngineChangeNotCommitted ||
			body.Reason != reason ||
			len(body.Details) != 1 || body.Details[0] != sentence {
			t.Fatalf("%s refusal status=%d body=%s", reason, commit.Code, commit.Body.String())
		}
	}
	// The general side-file sentence keeps its own reason.
	if got := newDNSEngineAgentRejectedError(dnsEngineSwitchIncompleteNamedPrefix + pdnsSideFileSentenceWire); got.reason != dnsEngineReasonPDNSDatabaseSideFile {
		t.Fatalf("general side-file reason = %q", got.reason)
	}
}

// A DNS server install refused because an earlier package run was cut off: the
// screen has the words in both languages, so the refusal carries its reason.
// The Agent's test (cmd/agent package_manager_run_test.go) pins the same text.
// A package left half unpacked has its own reason and the command that works,
// whole also when it names more packages than the recorded sentence holds.
func TestDNSEngineInterruptedPackageRunCarriesItsReason(t *testing.T) {
	const wire = "An earlier package installation on this server was cut off before it ended, so the server's package manager refuses every new change until that one is finished. The server owner runs `sudo dpkg --configure -a` on the server, waits until it ends, then starts the same change again."
	classified := newDNSEngineAgentRejectedError(dnsEngineSwitchIncompleteNamedPrefix + wire)
	if classified.hostSentence != wire || classified.reason != "package_manager_interrupted" {
		t.Fatalf("interrupted package run classified as %+v", classified)
	}
	many := []string{"redis-server", "libssl3:amd64"}
	for i := range 30 {
		many = append(many, fmt.Sprintf("a-package-with-a-long-name-%d", i))
	}
	for _, names := range [][]string{{"redis-server"}, many[:2], many} {
		repair := hostcmd.PackageRepair{Reinstall: names}
		recorder := httptest.NewRecorder()
		writeDNSEngineChangeNotCommitted(recorder, dnsEngineAgentRejection(dnsEngineSwitchIncompleteNamedPrefix+repair.Sentence()))
		var body apiErrorBody
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Reason != "package_reinstall_required" || body.Vars["command"] != "sudo apt-get install --reinstall "+strings.Join(names, " ") {
			t.Fatalf("%d packages: %+v", len(names), body)
		}
	}
}
