package main

import (
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The update screen names what holds the package system only from closed
// values the Agent sent with the package-manager reason; anything else is
// dropped, and a ready answer carries nothing.
func TestReadinessPassesOnlyAClosedPackageHolder(t *testing.T) {
	listRefresh := &transport.PackageManagerHolder{Kind: transport.PackageManagerHolderListRefresh, Unit: "apt-daily.service", Command: "apt-get", RunningSeconds: 6000}

	got := verifiedAgentMutationReadiness(transport.HostMutationReadinessResponse{
		Code: transport.HostMutationBusy, Reason: transport.HostMutationReasonPackageManager, Holder: listRefresh,
	})
	if got.Reason != transport.HostMutationReasonPackageManager || got.Holder == nil || *got.Holder != *listRefresh {
		t.Fatalf("package holder = %+v %+v", got, got.Holder)
	}

	for name, answer := range map[string]transport.HostMutationReadinessResponse{
		"unit of another kind": {Code: transport.HostMutationBusy, Reason: transport.HostMutationReasonPackageManager,
			Holder: &transport.PackageManagerHolder{Kind: transport.PackageManagerHolderListRefresh, Unit: "apt-daily-upgrade.service", Command: "dpkg"}},
		"command outside the set": {Code: transport.HostMutationBusy, Reason: transport.HostMutationReasonPackageManager,
			Holder: &transport.PackageManagerHolder{Kind: transport.PackageManagerHolderCommand, Command: "curl evil"}},
		"negative time": {Code: transport.HostMutationBusy, Reason: transport.HostMutationReasonPackageManager,
			Holder: &transport.PackageManagerHolder{Kind: transport.PackageManagerHolderCommand, Command: "apt", RunningSeconds: -1}},
		"another reason": {Code: transport.HostMutationBusy, Reason: transport.HostMutationReasonAgentMutation, Holder: listRefresh},
	} {
		if got := verifiedAgentMutationReadiness(answer); got.Holder != nil || got.Code != transport.HostMutationBusy {
			t.Fatalf("%s: %+v holder %+v", name, got, got.Holder)
		}
	}

	if got := verifiedAgentMutationReadiness(transport.HostMutationReadinessResponse{Ready: true, Holder: listRefresh}); !got.Ready || got.Holder != nil {
		t.Fatalf("ready answer = %+v holder %+v", got, got.Holder)
	}
}
