package transport

// HostPlatformResponse is the verified, non-secret host capability profile the
// panel uses for package- and service-manager routing. DistroID and VersionID
// are audit metadata only; authorization comes from the consistent verified
// family, package manager, service manager, and architecture tuple.
type HostPlatformResponse struct {
	DistroFamily   string `json:"distro_family"`
	PackageManager string `json:"package_manager"`
	ServiceManager string `json:"service_manager"`
	DistroID       string `json:"distro_id"`
	VersionID      string `json:"version_id"`
	Architecture   string `json:"architecture"`
}

// HostBootCycleMarker (alpha.151) follows the HostPlatform refusal of a host
// that is still starting when this boot's journal shows start jobs systemd
// deleted to break an ordering cycle; the units, separated by spaces, follow
// it to the end of the message. An earlier Agent never sends it.
const HostBootCycleMarker = "this boot's journal: systemd deleted the start of these units to break an ordering cycle:"
