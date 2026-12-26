package main

import (
	"errors"

	"github.com/alicelik/celikpanel/internal/hostcmd"
)

// dpkg refuses every package change after a run that was cut off, until that
// run is finished: with the button "Finish" (package_finish_handlers.go) or
// with the server's owner's one command (hostcmd.PackageRepair). The Agent puts
// the sentence with that command into its error; the Panel reads the command
// out of it here, for an install, a removal and a DNS server change alike, and
// every screen shows it with a copy button. The Panel never runs or sends it.
//
// Yarıda kesilen paket işleminden sonra sahibin çalıştırabileceği tek komut,
// Agent'ın hatasından burada okunur; Panel onu asla çalıştırmaz ve göndermez.
func packageRepairOf(err error) hostcmd.PackageRepair {
	if err == nil {
		return hostcmd.PackageRepair{}
	}
	var rejected *dnsEngineAgentRejectedError
	if errors.As(err, &rejected) && rejected.repair.Needed() {
		// Its own text may be shortened where it is recorded.
		return rejected.repair
	}
	return hostcmd.ReadPackageRepair(err.Error())
}

// packageRepairFromCommand reads a stored command back; only a command this
// product writes is accepted, so a damaged row cannot offer another one.
func packageRepairFromCommand(command string) hostcmd.PackageRepair {
	repair := hostcmd.ReadPackageRepair("`" + command + "`")
	if command == "" || repair.Command() != command {
		return hostcmd.PackageRepair{}
	}
	return repair
}

// packageRepairNote is the same for an answer that only read (an install or
// removal question, setup's review): apt can refuse even to simulate until an
// installation that was cut off is finished, and the screen then offers
// "Finish" there instead of an answer it does not have.
type packageRepairNote struct {
	Reason  string `json:"reason"`
	Command string `json:"command"`
}

func packageRepairNoteOf(text string) *packageRepairNote {
	repair := hostcmd.ReadPackageRepair(text)
	if !repair.Needed() {
		return nil
	}
	return &packageRepairNote{Reason: repair.Reason(), Command: repair.Command()}
}

// packageRepairVars is the command for an HTTP refusal's sentence.
func packageRepairVars(repair hostcmd.PackageRepair) map[string]string {
	if !repair.Needed() {
		return nil
	}
	return map[string]string{"command": repair.Command()}
}

// withPackageRepair adds the command to a stopped setup's error. One that
// already has a reason keeps it.
func withPackageRepair(failure *serviceOperationError, cause error) *serviceOperationError {
	if failure == nil || failure.Reason != "" || failure.RepairCommand != "" {
		return failure
	}
	repair := packageRepairOf(cause)
	if !repair.Needed() {
		repair = hostcmd.ReadPackageRepair(failure.Message)
	}
	failure.Reason, failure.RepairCommand = repair.Reason(), repair.Command()
	return failure
}
