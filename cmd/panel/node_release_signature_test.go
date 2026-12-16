package main

import (
	"strings"
	"testing"
)

// D-054: the Agent says why a Node.js download was not installed; the Panel
// keeps the three reasons apart, each with its own code and sentence.
func TestNodeInstallRefusalsKeepTheirOwnSentence(t *testing.T) {
	for code, words := range map[string]string{
		"node_signature_unreachable": "could not be fetched from nodejs.org",
		"node_signature_refused":     "was made by a key this panel does not know",
		"node_archive_unverified":    "does not match the checksum list Node.js signed",
		"":                           "",
	} {
		fixture := newServiceOperationTestFixture(t)
		seedInstalledServices(fixture.agent, "nginx")
		fixture.agent.nodeError, fixture.agent.nodeErrorCode = "the Agent's own words", code
		result, failure := fixture.panel.runNodeInstall(serviceOperationBoundContext(), "22.24.0", func(string) error { return nil })
		if failure == nil || result["success"] != false {
			t.Fatalf("%q: result=%v failure=%+v", code, result, failure)
		}
		want := code
		if code == "" {
			want = "node_runtime_install_failed"
		}
		if failure.Code != want || !strings.Contains(failure.Message, words) || !strings.Contains(failure.Cause.Error(), "the Agent's own words") {
			t.Fatalf("%q: %+v", code, failure)
		}
		if code != "" && !strings.Contains(failure.Message, "nothing was changed") {
			t.Fatalf("%q does not say that nothing was changed: %s", code, failure.Message)
		}
	}
	if nodeReleaseFailureMessages["node_signature_unreachable"] == nodeReleaseFailureMessages["node_signature_refused"] {
		t.Fatal("the two sentences are the same")
	}
	if !strings.Contains(nodeReleaseFailureMessages["node_signature_unreachable"], "try again") ||
		!strings.Contains(nodeReleaseFailureMessages["node_signature_refused"], "Do not install Node.js from another source") ||
		!strings.Contains(nodeReleaseFailureMessages["node_signature_refused"], "CelikPanel update brings the new key") {
		t.Fatal("a sentence does not say what to do")
	}
}

// D-054: the Agent installs exactly the requested release or nothing. An
// answer of "installed" is accepted only when the scan finds the requested
// release, the one the D-043 withdrawal check passed; another release of the
// same line is never taken for it.
func TestNodeInstallOnlyTheRequestedReleaseCounts(t *testing.T) {
	fixture := newServiceOperationTestFixture(t)
	seedInstalledServices(fixture.agent, "nginx")
	fixture.agent.nodeInstallsInstead = "22.23.1"
	result, failure := fixture.panel.runNodeInstall(serviceOperationBoundContext(), "22.24.0", func(string) error { return nil })
	if failure == nil || failure.Code != "node_runtime_install_failed" || result["success"] != false {
		t.Fatalf("another release: result=%v failure=%+v", result, failure)
	}
	if _, ok := result["installed_version"]; ok {
		t.Fatalf("the result names another release: %v", result)
	}

	fixture = newServiceOperationTestFixture(t)
	seedInstalledServices(fixture.agent, "nginx")
	result, failure = fixture.panel.runNodeInstall(serviceOperationBoundContext(), "22.24.0", func(string) error { return nil })
	if failure != nil || result["success"] != true || result["version"] != "22.24.0" {
		t.Fatalf("the requested release: result=%v failure=%+v", result, failure)
	}
}
