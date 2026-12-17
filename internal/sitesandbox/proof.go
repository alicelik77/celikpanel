package sitesandbox

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
)

// The proof before a sandboxed program is published: what systemd actually
// loaded (`systemctl show`) matches the profile, the unit's cgroup is in the
// SMTP block set, and it listens on loopback only. Any failure, and anything
// that cannot be read, is a refusal with a code; there is no "probably".

// Proof codes.
const (
	ProofOK               = "ok"
	ProofUnreadable       = "unreadable"
	ProofProperty         = "property_mismatch"
	ProofCgroup           = "cgroup_unexpected"
	ProofNotInSet         = "not_in_smtp_set"
	ProofEgressMissing    = "egress_rule_missing"
	ProofNotListening     = "not_listening"
	ProofListensElsewhere = "listens_elsewhere"
	ProofPortTaken        = "port_taken"
	// ProofSitePath: systemd would read a path inside the hosting tree on
	// the host, as root (a bind source or an environment file): a link
	// there would follow anywhere.
	ProofSitePath = "site_path_on_host"
)

// ProofResult is the outcome of Prove.
type ProofResult struct {
	OK     bool   `json:"ok"`
	Code   string `json:"code"`
	Detail string `json:"detail,omitempty"`
}

func refuse(code, format string, args ...any) ProofResult {
	return ProofResult{Code: code, Detail: fmt.Sprintf(format, args...)}
}

// Expectation is one `systemctl show` property and how it is compared.
type Expectation struct {
	Value    string
	Contains bool
	// Also are further texts the value must include (with Contains; R3a
	// second fix round: a property two of the unit's lines fill).
	Also []string
	// Either, when set, are the values the property may show, exactly one of
	// them (alpha.157 seventh fix round: how systemctl show prints a path
	// with the "-" prefix is for the lab to confirm on systemd 255 and 257).
	Either []string
	// Set, when set, are the space-separated words the property must show,
	// in any order and nothing else (the database tool's
	// RestrictAddressFamilies=; CompareShow only).
	Set []string
	// Sets, when set, are alternative word sets: the property must show
	// exactly one of them, in any order (the database tool's address rules,
	// which systemd prints as an unordered list; fix round 1, A4).
	Sets [][]string
}

// sameWords says whether got holds exactly the words of want, in any order.
func sameWords(got string, want []string) bool {
	fields := strings.Fields(got)
	if len(fields) != len(want) {
		return false
	}
	w := append([]string{}, want...)
	sort.Strings(fields)
	sort.Strings(w)
	return strings.Join(fields, " ") == strings.Join(w, " ")
}

// matches says whether a shown value meets the expectation (CompareShow).
func (e Expectation) matches(got string) bool {
	switch {
	case len(e.Sets) > 0:
		for _, set := range e.Sets {
			if sameWords(got, set) {
				return true
			}
		}
		return false
	case len(e.Set) > 0:
		return sameWords(got, e.Set)
	case len(e.Either) > 0:
		for _, value := range e.Either {
			if got == value {
				return true
			}
		}
		return false
	case e.Contains:
		for _, part := range append([]string{e.Value}, e.Also...) {
			if !strings.Contains(got, part) {
				return false
			}
		}
		return true
	}
	return got == e.Value
}

// describe is the expectation in words for a report.
func (e Expectation) describe() string {
	switch {
	case len(e.Sets) > 0:
		var forms []string
		for _, set := range e.Sets {
			forms = append(forms, strings.Join(set, " "))
		}
		return strings.Join(forms, ", or ") + " (in any order)"
	case len(e.Set) > 0:
		return strings.Join(e.Set, " ") + " (in any order)"
	case len(e.Either) > 0:
		return "one of " + strings.Join(e.Either, ", ")
	case e.Contains:
		return "including " + strings.Join(append([]string{e.Value}, e.Also...), ", ")
	}
	return e.Value
}

// ShowProperties are the properties Prove reads (systemctl show -p ...).
func ShowProperties() []string {
	return []string{
		"User", "Group", "ControlGroup", "NoNewPrivileges", "ProtectSystem", "ProtectHome", "PrivateTmp",
		"PrivateDevices", "ProtectKernelTunables", "ProtectKernelModules", "ProtectKernelLogs",
		"ProtectControlGroups", "ProtectClock", "ProtectHostname", "ProtectProc", "ProcSubset",
		"PrivateIPC", "PrivatePIDs", "RestrictSUIDSGID", "RestrictRealtime", "LockPersonality",
		"RemoveIPC", "MemoryDenyWriteExecute", "CapabilityBoundingSet", "AmbientCapabilities",
		"UMask", "MemoryMax", "MemorySwapMax", "TasksMax", "IPAddressDeny", "SocketBindDeny",
		"ExecStartPre", "ExecStartPost", "ExecStopPost", "ReadWritePaths", "LogRateLimitBurst",
		"BindPaths", "BindReadOnlyPaths", "EnvironmentFiles", "Requires", "After",
		// R3a third fix round (S1): a site's own PHP service's start limit.
		"StartLimitIntervalUSec", "StartLimitBurst",
		// 13 December 2026: the hidden paths, for the additional logins'
		// closed-in folders (LoginJailsHidden).
		"InaccessiblePaths",
	}
}

// Expected are the properties a unit rendered from p on a host with c must
// show. Only values whose `systemctl show` form is fixed are compared
// exactly; the rest by a fragment.
func Expected(p Profile, c Caps, unit string) map[string]Expectation {
	e := map[string]Expectation{
		"User":                  {Value: p.User},
		"Group":                 {Value: p.Group},
		"ControlGroup":          {Value: "/" + p.SliceUnit() + "/" + unit},
		"NoNewPrivileges":       {Value: "yes"},
		"ProtectSystem":         {Value: "strict"},
		"ProtectHome":           {Value: "yes"},
		"PrivateTmp":            {Value: "yes"},
		"PrivateDevices":        {Value: "yes"},
		"ProtectKernelTunables": {Value: "yes"},
		"ProtectKernelModules":  {Value: "yes"},
		"ProtectKernelLogs":     {Value: "yes"},
		"ProtectControlGroups":  {Value: "yes"},
		"ProtectClock":          {Value: "yes"},
		"ProtectHostname":       {Value: "yes"},
		"RestrictSUIDSGID":      {Value: "yes"},
		"RestrictRealtime":      {Value: "yes"},
		"LockPersonality":       {Value: "yes"},
		"RemoveIPC":             {Value: "yes"},
		"CapabilityBoundingSet": {Value: ""},
		"AmbientCapabilities":   {Value: ""},
		"UMask":                 {Value: kindUMask(p.Kind)},
		"LogRateLimitBurst":     {Value: "1000"},
	}
	if p.Kind == KindPHP {
		// alpha.157 ninth fix round: a site's own PHP service carries no
		// RestrictSUIDSGID= (render says why); systemd shows "no".
		e["RestrictSUIDSGID"] = Expectation{Value: "no"}
	}
	if p.Kind != KindPHP {
		// A site's PHP service has no limits of its own; its cgroup in the
		// site's slice (ControlGroup) is what puts it under the site's.
		e["MemoryMax"] = Expectation{Value: strconv.FormatInt(int64(p.Limits.MemoryMB)<<20, 10)}
		e["MemorySwapMax"] = Expectation{Value: "0"}
		e["TasksMax"] = Expectation{Value: strconv.Itoa(p.Limits.Tasks)}
	}
	if c.SystemdVersion >= 247 {
		e["ProtectProc"] = Expectation{Value: "invisible"}
		if ProcSubsetPID(p.Kind) {
			e["ProcSubset"] = Expectation{Value: "pid"}
		}
	}
	if c.SystemdVersion >= 248 {
		e["PrivateIPC"] = Expectation{Value: "yes"}
	}
	if c.SystemdVersion >= 257 && PrivatePIDs(p.Kind) {
		e["PrivatePIDs"] = Expectation{Value: "yes"}
	}
	if p.Kind == KindProgram {
		e["MemoryDenyWriteExecute"] = Expectation{Value: "yes"}
		if p.WriteExecute {
			// D-049: the Panel's record allows it, so the unit has no line and
			// systemd shows "no"; an owner's own drop-in that sets it again
			// ("yes") is their tightening and is accepted too. Without the
			// record, "no" is still refused above.
			e["MemoryDenyWriteExecute"] = Expectation{Either: []string{"no", "yes"}}
		}
	}
	// The address block wherever it is rendered (AddressBlockEnforced); the
	// port-bind rule only where systemd's BPF framework enforces it.
	if c.AddressBlockEnforced() && !c.UnitWithoutAddressBlock {
		e["IPAddressDeny"] = Expectation{Value: "169.254.0.0/16", Contains: true}
	}
	if c.socketBindEnforced() && c.SystemdVersion >= 249 {
		e["SocketBindDeny"] = Expectation{Value: "any", Contains: true}
	}
	// 13 December 2026: the additional logins' closed-in folders are hidden
	// from every kind but the database tool's (LoginJailsHidden): every unit
	// this release renders names it on every host, so every proof refuses its
	// absence. systemctl show prints the path with or without its "-"; both
	// contain it.
	if p.Kind != KindDBManager {
		e["InaccessiblePaths"] = Expectation{Value: LoginJailsHidden, Contains: true}
	}
	// The bind unit binds the folder before every start (its source is the
	// root-owned mount point); where the host holds it, the unit's helper
	// lines load the SMTP block.
	e["Requires"] = Expectation{Value: BindUnit(p.Unit), Contains: true}
	e["After"] = Expectation{Value: BindUnit(p.Unit), Contains: true}
	if c.EgressEnforced() {
		e["ExecStartPre"] = Expectation{Value: "argv[]=" + UnitHelperCommand(p.Unit, EgressAddArgs(p.Unit)), Contains: true}
		e["ExecStopPost"] = Expectation{Value: "argv[]=" + UnitHelperCommand(p.Unit, EgressRemoveArgs(p.Unit)), Contains: true}
	}
	if p.Kind == KindPHP {
		// R3a fix round (A-B1): the step that gives the socket folder to root
		// once the service's own master listens in it. Second fix round
		// (N-B1): the step that takes the published socket away at every
		// stop. alpha.157 seventh fix round: no runtime folder; the site's
		// socket folder is the one writable path (with "-", in either printed
		// form, nothing else), and the root step that makes the folders runs
		// before the start.
		e["ExecStartPost"] = Expectation{Value: "argv[]=" + SiteHelperPath + " " + strings.Join(PHPSocketLockArgs(p.SiteID), " "), Contains: true}
		folder := PHPSocketFolder(p.SiteID)
		e["ReadWritePaths"] = Expectation{Either: []string{"-" + folder, folder}}
		prepare := "argv[]=" + SiteHelperPath + " " + strings.Join(PHPSocketPrepareArgs(p.SiteID), " ")
		if pre, ok := e["ExecStartPre"]; ok {
			pre.Also = append(pre.Also, prepare)
			e["ExecStartPre"] = pre
		} else {
			e["ExecStartPre"] = Expectation{Value: prepare, Contains: true}
		}
		unpublish := "argv[]=" + SiteHelperPath + " " + strings.Join(PHPSocketUnpublishArgs(p.SiteID), " ")
		if stop, ok := e["ExecStopPost"]; ok {
			stop.Also = append(stop.Also, unpublish)
			e["ExecStopPost"] = stop
		} else {
			e["ExecStopPost"] = Expectation{Value: unpublish, Contains: true}
		}
		// R3a third fix round (S1): ten starts in ten minutes. systemctl show
		// prints the interval as a time span (600 s is "10min").
		e["StartLimitIntervalUSec"] = Expectation{Value: strconv.Itoa(PHPStartLimitIntervalSec/60) + "min"}
		e["StartLimitBurst"] = Expectation{Value: strconv.Itoa(PHPStartLimitBurst)}
	}
	e["BindPaths"] = Expectation{Value: BindSource(p.Unit) + ":" + p.AppDir, Contains: true}
	if p.Kind != KindDBManager && !c.UnitWithoutAccountView {
		// R4b: the site account's filtered /etc/passwd (and, on the same line,
		// its /etc/group) is bound over the real one in every site unit.
		view := Expectation{Value: AccountViewPasswd(p.User) + ":/etc/passwd", Contains: true}
		if p.RuntimeDir != "" {
			view.Also = []string{p.RuntimeDir}
		}
		e["BindReadOnlyPaths"] = view
	} else if p.RuntimeDir != "" {
		e["BindReadOnlyPaths"] = Expectation{Value: p.RuntimeDir, Contains: true}
	}
	return e
}

// sitePathsOnHost lists the paths systemd reads on the host as root that lie
// in the hosting tree: bind sources and environment files.
func sitePathsOnHost(props map[string]string) []string {
	base := hostingpath.HostingBase()
	inTree := func(p string) bool { return p == base || strings.HasPrefix(p, base+"/") }
	var out []string
	for _, name := range []string{"BindPaths", "BindReadOnlyPaths"} {
		for _, field := range strings.Fields(props[name]) {
			source, _, _ := strings.Cut(strings.TrimPrefix(field, "-"), ":")
			if inTree(source) {
				out = append(out, name+" "+source)
			}
		}
	}
	for _, line := range strings.Split(props["EnvironmentFiles"], "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && inTree(strings.TrimPrefix(fields[0], "-")) {
			out = append(out, "EnvironmentFiles "+fields[0])
		}
	}
	return out
}

// ParseShow reads `systemctl show` output into properties.
func ParseShow(output string) map[string]string {
	props := map[string]string{}
	for _, line := range strings.Split(output, "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			key = strings.TrimSpace(key)
			if prev, seen := props[key]; seen {
				// ExecStartPre and the like repeat: keep every line.
				props[key] = prev + "\n" + strings.TrimSpace(value)
				continue
			}
			props[key] = strings.TrimSpace(value)
		}
	}
	return props
}

// ProofInput is what the Agent read for one running unit.
type ProofInput struct {
	Unit    string
	Profile Profile
	Caps    Caps
	// Show is `systemctl show <unit> -p <ShowProperties>` output.
	Show string
	// SetElements are ParseSetElements of the SMTP set (nil: unreadable).
	SetElements []string
	// OutputChain is `nft list chain inet celikpanel_egress output`.
	OutputChain string
	// Listen is the listen proof of the unit's processes (nil: the unit
	// listens on nothing, an install step).
	Listen *ListenProof
}

// Prove compares a running unit with its profile. It fails closed: the
// first mismatch, and anything missing, is the refusal.
func Prove(in ProofInput) ProofResult {
	if !ValidUnitName(in.Unit) {
		return refuse(ProofUnreadable, "not a sandboxed unit name")
	}
	if strings.TrimSpace(in.Show) == "" {
		return refuse(ProofUnreadable, "systemd's view of %s could not be read", in.Unit)
	}
	props := ParseShow(in.Show)
	expected := Expected(in.Profile, in.Caps, in.Unit)
	names := make([]string, 0, len(expected))
	for name := range expected {
		names = append(names, name)
	}
	sort.Strings(names)
	if paths := sitePathsOnHost(props); len(paths) > 0 {
		return refuse(ProofSitePath, "%s: systemd reads %s on the host; a link there would be followed as root", in.Unit, strings.Join(paths, ", "))
	}
	// The unit runs in its site's slice or, not moved yet, in the system
	// slice (S4 R2a): both are depth two, where the SMTP set matches. Which
	// one the caller rendered does not decide; the set element below is
	// read from the cgroup the unit really runs in.
	cgroup, ok := props["ControlGroup"]
	allowed := false
	for _, candidate := range AllowedControlGroups(in.Profile.SiteID, in.Unit) {
		allowed = allowed || (ok && cgroup == candidate)
	}
	if !allowed {
		return refuse(ProofCgroup, "%s runs in %q, not %s", in.Unit, cgroup, strings.Join(AllowedControlGroups(in.Profile.SiteID, in.Unit), " or "))
	}
	for _, name := range names {
		if name == "ControlGroup" {
			continue
		}
		want := expected[name]
		got, ok := props[name]
		if !ok {
			return refuse(ProofProperty, "%s: systemd did not show %s", in.Unit, name)
		}
		if len(want.Either) > 0 {
			matched := false
			for _, value := range want.Either {
				matched = matched || got == value
			}
			if !matched {
				return refuse(ProofProperty, "%s: %s is %q, expected one of %q", in.Unit, name, got, want.Either)
			}
			continue
		}
		if want.Contains {
			for _, part := range append([]string{want.Value}, want.Also...) {
				if !strings.Contains(got, part) {
					return refuse(ProofProperty, "%s: %s does not include %s", in.Unit, name, part)
				}
			}
			continue
		}
		if got != want.Value {
			return refuse(ProofProperty, "%s: %s is %q, expected %q", in.Unit, name, got, want.Value)
		}
	}
	if in.Caps.EgressEnforced() {
		if !strings.Contains(in.OutputChain, "@"+EgressSet) || !strings.Contains(in.OutputChain, "reject") {
			return refuse(ProofEgressMissing, "the SMTP block rule of inet %s is not loaded", EgressTable)
		}
		if in.SetElements == nil {
			return refuse(ProofUnreadable, "the SMTP block set could not be read")
		}
		if !InSetCgroup(in.SetElements, cgroup) {
			return refuse(ProofNotInSet, "%s is not in the SMTP block set", in.Unit)
		}
	}
	if in.Listen != nil {
		switch {
		case len(in.Listen.Exposed) > 0:
			return refuse(ProofListensElsewhere, "%s listens on %s", in.Unit, strings.Join(in.Listen.Exposed, ", "))
		case in.Listen.Squatted:
			return refuse(ProofPortTaken, "another program holds the port of %s", in.Unit)
		case !in.Listen.Serving:
			return refuse(ProofNotListening, "%s does not listen on its loopback port", in.Unit)
		}
	}
	return ProofResult{OK: true, Code: ProofOK}
}
