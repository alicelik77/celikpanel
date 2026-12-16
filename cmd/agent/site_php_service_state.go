package main

import (
	"context"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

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
	// R3a fourth fix round (minor 4): the same one show also reads each
	// unit's drop-ins (DropInPaths) and its Group (for the proof below).
	args := append(append([]string{"show"}, units...), "--property=Id,ActiveState,UnitFileState,User,Group,DropInPaths")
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
		// R3a third fix round (S4), fourth fix round (minors 4 and 5): the
		// owner's drop-ins of a running unit (systemd's DropInPaths; an empty
		// folder is none) are named only while the sandbox proof does NOT
		// confirm the site's limits with them; drop-ins whose limits prove
		// fine are named nowhere. The proof is a read (systemctl show, nft
		// list), made only for a running unit that has drop-ins. A unit that
		// does not run is not proven (its own line says it is stopped; Apply
		// starts it, proves it and names them).
		if dropIns := perSitePHPDropInPaths("DropInPaths=" + props["DropInPaths"]); len(dropIns) > 0 && (state.ActiveState == "active" || state.ActiveState == "reloading") {
			if why, ok := perSitePHPStateProof(id, props["User"], props["Group"]); !ok {
				state.OwnerFiles = append(state.OwnerFiles, dropIns...)
				// R3a fifth fix round (SF-b): what the proof could not
				// confirm goes with them; the drop-ins may be the cause, or
				// not (a table that is gone, a property that differs).
				state.LimitsUnconfirmed = boundedDetail(why, nil)
			}
		}
		states = append(states, state)
	}
	return states, nil
}

// perSitePHPStateProof proves a running site's own PHP service for the state
// read (R3a fourth fix round, minor 5): the profile Apply proves it with,
// built from the unit's User=, Group= and the home its unit file binds (one
// bounded read of that file; a unit file that names no single home cannot be
// proven). It reads only. ok with "" when the site's limits are confirmed;
// otherwise the proof's reason.
var perSitePHPStateProof = func(siteID int, user, group string) (string, bool) {
	_, homes, why := perSitePHPUnitUsersAndHomes(siteID)
	if why != "" {
		return why, false
	}
	if len(homes) != 1 || user == "" {
		return "the unit file does not name exactly one site home and account", false
	}
	if group == "" {
		group = user
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	caps := perSitePHPCaps(ctx)
	// 10 Dec 2026: a unit file without the address block line (written before
	// this release rendered it here, until the step after the start adds it;
	// or kept as the owner changed it, which that step names) is proven
	// without that line: its absence is not the drop-ins' doing and is not
	// said to be.
	if carries, known := siteUnitFileCarriesAddressBlock(perSitePHPUnitFile(siteID)); caps.AddressBlockEnforced() && known && !carries {
		caps.UnitWithoutAddressBlock = true
	}
	// R4b: the same for the site account's filtered account files (a file
	// written before R4b, until the site view step gives it the bind, or kept
	// as the owner changed it, which that step names).
	if carries, known := siteUnitFileCarriesAccountView(perSitePHPUnitFile(siteID)); known && !carries {
		caps.UnitWithoutAccountView = true
	}
	service := services.PerSitePHPService{SiteID: siteID, User: user, Group: group, Home: homes[0], Caps: caps}
	if proof := perSitePHPProve(ctx, service.Profile(), caps); !proof.OK {
		return proof.Code + ": " + proof.Detail, false
	}
	return "", true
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
