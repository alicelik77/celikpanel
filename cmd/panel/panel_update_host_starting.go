package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// The update check on a server that has not finished starting (alpha.151,
// boot ordering; alpha.150 lab: the remote database filter's timer closed an
// ordering cycle, systemd deleted cloud-init-network.service's start job and
// the boot stayed "starting" for ever).
//
// The check proves that this host could authorize the update's start, and
// that needs the host's identity, which the Agent refuses while systemd
// reports the server as starting (Agent.HostPlatform, a host mutation's
// pre-dispatch check). Before this the administrator was told "Signed-update
// trust is unavailable". Now the refusal says that the server has not
// finished starting, and, when this boot's journal shows start jobs systemd
// deleted to break an ordering cycle (the Agent names them after
// transport.HostBootCycleMarker), the one command that lets the boot finish:
// starting exactly those units (the lab: sudo systemctl start --
// cloud-init-network.service; on Ubuntu 24.04 the unit is cloud-init.service).
// Nothing else changes: the check and the update stay refused until the host
// can be verified, and the stored reason of the check stays not_supported.
//
// Açılışı bitmemiş sunucuda güncelleme denetimi: ret nedeni ve açılışı
// tamamlayan tek komutu söyler.

const (
	// panelUpdateHostStartingCode is a code of its own (a screen part's
	// words), not a reason of PANEL_UPDATE_UNAVAILABLE, whose words the shell
	// must have before any screen loads.
	panelUpdateHostStartingCode    = "PANEL_UPDATE_HOST_STARTING"
	panelUpdateReasonHostBootCycle = "host_boot_cycle"
)

// panelUpdateBootCycleUnit is a unit name that is safe in the command shown.
var panelUpdateBootCycleUnit = regexp.MustCompile(`^[A-Za-z0-9:_.@][A-Za-z0-9:_.@-]{0,199}\.(service|timer|socket|target|mount|path|swap|device|scope|slice)$`)

// panelUpdateHostStarting reads a refused host identity: whether systemd
// still reports the server as starting, and the start jobs the Agent found
// deleted to break an ordering cycle at this boot (at most four).
func panelUpdateHostStarting(err error) (bool, []string) {
	// Only the boot states (starting, initializing: hostStillStartingError,
	// the classifier every other change uses); systemd "stopping",
	// "maintenance" and a refused /run/systemd/private (a tamper signal) keep
	// the answer they had before alpha.151 (fix round, review finding 3).
	if err == nil || !errors.Is(err, errAgentRPCPlatformIdentityUnavailable) || !hostStillStartingError(err) {
		return false, nil
	}
	message := err.Error()
	_, after, found := strings.Cut(message, transport.HostBootCycleMarker)
	if !found {
		return true, nil
	}
	var units []string
	for _, unit := range strings.Fields(after) {
		if !panelUpdateBootCycleUnit.MatchString(unit) {
			return true, nil
		}
		units = append(units, unit)
		if len(units) == 4 {
			break
		}
	}
	return true, units
}

// writePanelUpdateHostStarting answers the check with
// PANEL_UPDATE_HOST_STARTING, refined by host_boot_cycle when the journal
// named the deleted start jobs; until the screen's words are loaded the page
// shows the English sentence below.
func writePanelUpdateHostStarting(w http.ResponseWriter, err error, units []string) {
	if err != nil {
		log.Printf("[panel-update] unavailable while the server is starting: %v", err)
	}
	body := apiErrorBody{
		Error: "this server has not finished starting (systemd still reports it as starting), so the update cannot be checked or started; nothing was changed. Check for updates again once the server has started",
		Code:  panelUpdateHostStartingCode,
	}
	if hostSystemdNoAnswer(err) {
		body.Error = "this server is busy: its system manager (systemd) did not answer in time, so it is not known yet whether the update can be checked or started; nothing was changed. Check for updates again in a few minutes"
		body.Reason = hostStartingReasonNoAnswer
	}
	if len(units) > 0 {
		// Second fix round (review finding 3): only what is known. When the
		// deleted start is the filter's own service or timer the boot ends
		// by itself; when it is cloud-init's it does not. So the words say
		// that the update waits for the end of the boot and that the
		// administrator runs the command if the boot has not finished by
		// itself within a few minutes, never that it cannot end.
		names := strings.Join(units, " ")
		command := "sudo systemctl start -- " + names
		body.Error = "this server has not finished starting: at this boot systemd deleted the start of " + names +
			" to break an ordering cycle, so the update cannot be checked or started until the server has finished starting; nothing was changed. " +
			"If it has not finished by itself within a few minutes, the server's administrator runs " + command + " on the server; then check for updates again"
		body.Reason = panelUpdateReasonHostBootCycle
		body.Vars = map[string]string{"units": names, "command": command}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusServiceUnavailable)
	_ = json.NewEncoder(w).Encode(body)
}
