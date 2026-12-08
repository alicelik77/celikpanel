package transport

// Security emergency (alpha.117, D-043), Agent side. The Panel names a
// component (and a PHP version); the Agent finds that component's own
// systemd units itself, so the Panel can never name an arbitrary unit.
//
// Güvenlik acil durumu: Panel bileşeni (ve PHP sürümünü) adlandırır; Agent
// bileşenin kendi systemd birimlerini kendisi bulur.

// EmergencyUnitState is one unit as systemd reports it.
type EmergencyUnitState struct {
	Present bool `json:"present"`
	// Active: running (active, activating or reloading).
	Active bool `json:"active"`
	// Masked: the unit cannot be started (masked or masked-runtime).
	Masked bool `json:"masked"`
	// Disabled (R3a part 5, additive) is read for a site's own PHP service
	// (celikphp-<id>) only: its unit file is "disabled", so it does not
	// start at boot. systemctl mask cannot hold such a unit (its file is in
	// /etc/systemd/system), so a lock stops and disables it instead, and an
	// unlock enables only one the lock disabled. Always false for every
	// other unit, and false in a before-image an earlier release stored
	// (which never disabled one), so those compare as before.
	Disabled bool `json:"disabled,omitempty"`
}

// EmergencyUnitObservation is one unit of the component.
type EmergencyUnitObservation struct {
	Unit  string             `json:"unit"`
	State EmergencyUnitState `json:"state"`
}

// EmergencyUnitsInspectRequest asks for the component's units (read-only).
type EmergencyUnitsInspectRequest struct {
	// Service is php-fpm, mariadb or postgresql.
	Service string `json:"service"`
	// Version is the PHP line for php-fpm; empty otherwise.
	Version string `json:"version,omitempty"`
}

// EmergencyUnitsInspectResponse lists the units in a stable order. An empty
// list with no Error means the component has no unit on this server.
type EmergencyUnitsInspectResponse struct {
	Units []EmergencyUnitObservation `json:"units"`
	Error string                     `json:"error,omitempty"`
}

// SetEmergencyUnitLockRequest locks (stop, then mask) or unlocks (unmask,
// then start only what ran before) the component's units. Before is the
// captured before-image, unit -> state; an unlock is compare-and-set against
// it, so a unit the owner unmasked or started meanwhile is left as it is.
type SetEmergencyUnitLockRequest struct {
	ExpectedBuildCommit string                        `json:"expected_build_commit"`
	Service             string                        `json:"service"`
	Version             string                        `json:"version,omitempty"`
	Lock                bool                          `json:"lock"`
	Before              map[string]EmergencyUnitState `json:"before"`
}

// SetEmergencyUnitLockResponse: Applied when every unit reads as wanted
// afterwards (Changed when something was done); Conflict when a unit was
// changed by someone else (left alone, Error says which).
type SetEmergencyUnitLockResponse struct {
	SuspensionApplyResult
	Units []EmergencyUnitObservation `json:"units"`
	// OwnerLinks (R3a fifth fix round, SF-a; additive): links the server's
	// owner made by hand to a site's own PHP service (systemctl add-wants or
	// add-requires) that the lock could not record before it disabled the
	// service, or that the unlock could not put back after it enabled it
	// again: one sentence naming each with the command the owner runs. ""
	// when there is none. An earlier Panel ignores it.
	OwnerLinks string `json:"owner_links,omitempty"`
	// ChangedFrom (R3a sixth fix round, SF-2; additive): on a lock, every
	// unit the lock changed (stopped, masked or disabled), with the state the
	// Agent read under its lock's mutex just before changing it; also when a
	// later step failed. The Panel adds each unit its stored before-image
	// lacks (one that came onto the version between the Panel's reading and
	// the lock, as a site's own PHP service moved there by a switch), so the
	// unlock puts it back as it was. Absent on an unlock and from an earlier
	// Agent; an earlier Panel ignores it.
	ChangedFrom map[string]EmergencyUnitState `json:"changed_from,omitempty"`
}

// SetEmergencyAppLockRequest (alpha.117, D-043) writes or removes the start
// lock of one Node.js application: a systemd drop-in that refuses to start
// the application while its unit runs the withdrawn Node.js version. The
// Agent writes only its own file and removes it only while it is exactly
// what it wrote; a file changed on the server is left as it is.
type SetEmergencyAppLockRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	SiteID              int    `json:"site_id"`
	// NodeVersion is the withdrawn Node.js version the lock refuses.
	NodeVersion string `json:"node_version"`
	Lock        bool   `json:"lock"`
}

// SetEmergencyAppLockResponse: Applied when the lock reads as wanted
// (Changed when the file was written or removed); Conflict when the file
// was changed on the server and kept (Error and Path say which).
type SetEmergencyAppLockResponse struct {
	SuspensionApplyResult
	Path string `json:"path,omitempty"`
}
