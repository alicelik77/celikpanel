package main

import (
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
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

// perSitePHPAccountUID resolves a unit's User= to its uid (-1 when it cannot
// be read); a seam.
var perSitePHPAccountUID = func(name string) int {
	account, err := user.Lookup(name)
	if err != nil {
		return -1
	}
	uid, err := strconv.Atoi(account.Uid)
	if err != nil {
		return -1
	}
	return uid
}

// perSitePHPListensEarlier says whether a site's own PHP configuration still
// listens at the published socket path (a seam).
var perSitePHPListensEarlier = services.PerSitePHPConfigListensEarlier

// readPerSitePHPServiceStates reads every site's own PHP service: ONE
// `systemctl show` for all of them (R3a fix round, L-M2), whose answer holds
// one block per unit, in the order asked, separated by an empty line. R3a fix
// round (A-B1; N-B1): for a running one, its published socket is checked as
// every root reader checks it before it connects (its folder root's and
// writable by nobody else, php.sock a socket of the unit's account, no link
// followed); a failed check is SocketUnsafe. Nothing is changed and nothing
// connects.
func readPerSitePHPServiceStates() ([]transport.SitePHPServiceState, error) {
	units, err := perSitePHPServiceUnits()
	if err != nil {
		return nil, err
	}
	states := []transport.SitePHPServiceState{}
	if len(units) == 0 {
		return states, nil
	}
	args := append(append([]string{"show"}, units...), "--property=Id,ActiveState,UnitFileState,User")
	out, err := appUnitSystemctl(systemctlArgs(args...)...)
	if err != nil {
		return nil, fmt.Errorf("systemctl show of %d PHP services: %v", len(units), err)
	}
	blocks := map[string]map[string]string{}
	for _, block := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n\n") {
		props := map[string]string{}
		for _, line := range strings.Split(block, "\n") {
			key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
			if ok {
				props[key] = value
			}
		}
		if props["Id"] != "" {
			blocks[props["Id"]] = props
		}
	}
	for _, unit := range units {
		props := blocks[unit]
		if props == nil || props["ActiveState"] == "" {
			return nil, fmt.Errorf("systemctl returned no state for %s", unit)
		}
		id, _ := services.PerSitePHPUnitSiteID(unit)
		state := transport.SitePHPServiceState{
			SiteID: id, Unit: strings.TrimSuffix(unit, ".service"),
			ActiveState: props["ActiveState"], UnitFileState: props["UnitFileState"],
		}
		if state.ActiveState == "active" || state.ActiveState == "reloading" {
			if err := perSitePHPSocketCheck(id, perSitePHPAccountUID(props["User"])); err != nil {
				state.SocketUnsafe = err.Error()
			}
		}
		// R3a second fix round (N-B1): a configuration an earlier build of
		// this release wrote, listening at the published path (one bounded
		// read of the file; nothing is changed).
		state.ListensEarlier = perSitePHPListensEarlier(id)
		// R3a fix round (L-S2): a file kept as the owner changed it has
		// CelikPanel's own text beside it (one Lstat each; nothing is read).
		for _, path := range []string{services.PerSitePHPConfigPath(id), filepath.Join(perSitePHPUnitDir, unit)} {
			if info, err := os.Lstat(path + services.SiteFilePendingSuffix); err == nil && info.Mode().IsRegular() {
				state.OwnerFiles = append(state.OwnerFiles, path)
			}
		}
		// R3a third fix round (S4): the owner's drop-in folder beside the
		// unit is an owner's file too (one Lstat; nothing in it is read).
		if dropIn := perSitePHPDropIn(id); dropIn != "" {
			state.OwnerFiles = append(state.OwnerFiles, dropIn)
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
