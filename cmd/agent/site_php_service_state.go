package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The sites' own PHP services as systemd reports them (R3a part 5, 2 Dec
// 2026): a read for Problems now ("a site's own PHP service is not running")
// and the site's PHP page. It starts, stops or writes nothing: one
// `systemctl show` per unit file celikphp-<id>.service found in
// /etc/systemd/system. A service that ends up not running after a server
// event (an extension or php.ini change whose reload it did not take, a
// failed start at boot because the SMTP table or the sandbox helper refused
// it) is found here, whatever stopped it.
//
// Sitelerin kendi PHP hizmetleri systemd'nin bildirdiği gibi okunur; hiçbir
// şey başlatılmaz, durdurulmaz ya da yazılmaz.

// perSitePHPServiceUnits lists, sorted, the sites' own PHP services whose
// unit file is on the server (regular files only, as the emergency reads).
func perSitePHPServiceUnits() ([]string, error) {
	entries, err := os.ReadDir(perSitePHPUnitDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var units []string
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".service") || !perSitePHPUnit(name) || !entry.Type().IsRegular() {
			continue
		}
		units = append(units, name)
	}
	sort.Strings(units)
	return units, nil
}

// readPerSitePHPServiceStates reads every site's own PHP service.
func readPerSitePHPServiceStates() ([]transport.SitePHPServiceState, error) {
	units, err := perSitePHPServiceUnits()
	if err != nil {
		return nil, err
	}
	states := []transport.SitePHPServiceState{}
	for _, unit := range units {
		id, _ := services.PerSitePHPUnitSiteID(unit)
		out, err := appUnitSystemctl(systemctlArgs("show", unit, "--property=ActiveState,UnitFileState")...)
		if err != nil {
			return nil, fmt.Errorf("systemctl show %s: %v", unit, err)
		}
		state := transport.SitePHPServiceState{SiteID: id, Unit: strings.TrimSuffix(unit, ".service")}
		for _, line := range strings.Split(string(out), "\n") {
			key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
			switch key {
			case "ActiveState":
				state.ActiveState = value
			case "UnitFileState":
				state.UnitFileState = value
			}
		}
		if state.ActiveState == "" {
			return nil, fmt.Errorf("systemctl returned no state for %s", unit)
		}
		states = append(states, state)
	}
	return states, nil
}

// SitePHPServicesV1 reports every site's own PHP service. Read-only.
func (a *Agent) SitePHPServicesV1(_ *transport.Empty, resp *transport.SitePHPServicesResponse) error {
	if resp == nil {
		return nil
	}
	states, err := readPerSitePHPServiceStates()
	if err != nil {
		*resp = transport.SitePHPServicesResponse{Error: err.Error()}
		return nil
	}
	*resp = transport.SitePHPServicesResponse{Services: states}
	return nil
}
