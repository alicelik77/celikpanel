package sitesandbox

import (
	"regexp"
	"strconv"
	"strings"
)

// Caps is what the host's systemd, kernel and nftables can enforce. The
// Agent's read-only probe (SandboxCapsV1) fills it; nothing is changed to
// learn it.
type Caps struct {
	// SystemdVersion is the major version of the running systemd (0:
	// unknown).
	SystemdVersion int `json:"systemd_version"`
	// BPFFramework: systemd was built with +BPF_FRAMEWORK. Without it
	// SocketBind* is accepted and silently not enforced (its cgroup/bind
	// programs come from that framework). IPAddressDeny= does not need it
	// (systemd's own cgroup program, since 235; it needs the unified
	// hierarchy only): measured on Ubuntu 24.04 (systemd 255,
	// -BPF_FRAMEWORK) in the lab of 9 December 2026.
	BPFFramework bool `json:"bpf_framework"`
	// CgroupV2: the unified cgroup hierarchy is mounted.
	CgroupV2 bool `json:"cgroup_v2"`
	// NFTSocketCgroup: nftables accepts the egress table (a set of type
	// "socket cgroupv2 level 2"); checked with nft --check, which applies
	// nothing.
	NFTSocketCgroup bool `json:"nft_socket_cgroupv2"`
	// ResolverInBlock (11 Dec 2026): a name server /etc/resolv.conf names
	// that lies inside DeniedAddresses (resolvers.go; the first three the
	// resolver library asks); "" when none. Where it is set the address block
	// is not rendered: IPAddressDeny= has no port and would stop the
	// programs' name lookups. A note, not a gap (NoteResolverInBlock).
	ResolverInBlock string `json:"resolver_in_block,omitempty"`
	// Container (11 Dec 2026): what systemd's own /run/systemd/container
	// says ("" outside a container). Inside a container the container
	// manager decides whether systemd's cgroup programs attach; CelikPanel
	// cannot confirm it. A note, not a gap (NoteContainer).
	Container string `json:"container,omitempty"`
	// UnitWithoutAddressBlock is never probed and never sent: a reader that
	// proves ONE running unit whose file does not carry AddressBlockLine yet
	// (written before this release rendered it on this host, and not yet
	// reached by the step after the start, or kept as the owner changed it)
	// sets it, so the proof does not report the missing line as the fault of
	// something else, such as the owner's drop-ins. The step's own record
	// names a unit it could not give the line.
	UnitWithoutAddressBlock bool `json:"-"`
	// UnitWithoutAccountView (R4b) is the same for the site account's
	// filtered account files: a reader that proves ONE running unit whose
	// file does not bind them yet (written before R4b and not yet reached by
	// the site view step, or kept as the owner changed it) sets it, so the
	// proof does not blame something else for the missing bind. The site view
	// step names a unit it could not give the view.
	UnitWithoutAccountView bool `json:"-"`
	// NFTCheckUnanswered is never sent (fix round 1 of the database tool's
	// part D, 11 December 2026): the nft --check of the SMTP block's table
	// gave no answer (it could not be run, was killed or ran out of time),
	// with what happened. NFTSocketCgroup is then false, as before, but that
	// is an unknown result, not "nftables cannot" (EgressAnswer).
	NFTCheckUnanswered string `json:"-"`
}

// The three answers to "can this host hold the SMTP block" (fix round 1 of
// the database tool's part D): it holds it; it verifiably cannot (the
// unified hierarchy is not mounted, nft is not installed, or nft checked the
// table and refused it); the check gave no answer.
const (
	EgressHolds   = "holds"
	EgressCannot  = "cannot"
	EgressUnknown = "unknown"
)

// EgressAnswer is the host's answer with its reason in plain words ("" for
// EgressHolds). Only the database tool's Agent calls read it; EgressEnforced
// is unchanged for everything else.
func (c Caps) EgressAnswer() (answer, reason string) {
	switch {
	case c.EgressEnforced():
		return EgressHolds, ""
	case !c.CgroupV2:
		return EgressCannot, "the unified cgroup hierarchy is not mounted"
	case c.NFTCheckUnanswered != "":
		return EgressUnknown, "nftables' check of the SMTP block's table gave no answer: " + c.NFTCheckUnanswered
	}
	return EgressCannot, "nftables on this server cannot match a program's group (or nft is not installed)"
}

// Gap names one protection this host does not enforce.
type Gap string

const (
	// GapSystemdOld: systemd is older than 249 (SocketBind and the
	// directives after it are missing).
	GapSystemdOld Gap = "systemd_old"
	// GapSystemdUnknown: the systemd version could not be read.
	GapSystemdUnknown Gap = "systemd_unknown"
	// GapBPF: the port-bind rule (SocketBind) is not enforced (systemd
	// without its BPF framework). The address block is not part of this gap.
	GapBPF Gap = "bpf_missing"
	// GapCgroupV2: no unified cgroup hierarchy; neither the address block,
	// the port-bind rule nor the SMTP block can attach.
	GapCgroupV2 Gap = "cgroup_v2_missing"
	// GapNFTCgroup: the SMTP egress block cannot be loaded.
	GapNFTCgroup Gap = "nft_cgroup_missing"
)

// Note names a fact about this host that is shown beside the gaps but is
// not one (fix round 2, 11 Dec 2026): it does not make the host reduced, it
// is never part of what the administrator accepts (siteruntime.GapsCovered,
// an offering's accepted gaps) and it closes no operation. An acceptance
// recorded before a note appeared stays valid while it stands.
type Note string

const (
	// NoteResolverInBlock: this host asks names at an address inside
	// DeniedAddresses, so the address block is not written into site
	// programs here (their name lookups would stop). Only where the unified
	// hierarchy is mounted: without it GapCgroupV2 already names the block.
	// The site reach rules, where in force, still refuse the metadata
	// service apart from name lookups; nothing is refused by the note.
	NoteResolverInBlock Note = "resolver_in_block"
	// NoteContainer: systemd runs inside a container, where the address
	// block and the port rules may be without effect and CelikPanel cannot
	// confirm them. Unknown is not a refusal (D-024): nothing is closed.
	NoteContainer Note = "container"
)

// Extra names a protection only newer systemd adds; its absence does not
// reduce the level (the base set holds without it).
type Extra string

const (
	ExtraPrivatePIDs         Extra = "private_pids"
	ExtraStrictControlGroups Extra = "strict_control_groups"
)

// MinSystemd is the oldest systemd of a supported system (Ubuntu 22.04).
const MinSystemd = 249

// Assessment is the level of a host and why. Notes are shown beside the
// gaps and change neither the level nor the gaps.
type Assessment struct {
	Level  Level   `json:"level"`
	Gaps   []Gap   `json:"gaps"`
	Extras []Extra `json:"extras"`
	Notes  []Note  `json:"notes"`
}

// Assess derives the level from the capabilities. Only the gaps decide it.
func Assess(c Caps) Assessment {
	a := Assessment{Level: LevelFull, Gaps: []Gap{}, Extras: []Extra{}, Notes: []Note{}}
	switch {
	case c.SystemdVersion == 0:
		a.Gaps = append(a.Gaps, GapSystemdUnknown)
	case c.SystemdVersion < MinSystemd:
		a.Gaps = append(a.Gaps, GapSystemdOld)
	}
	if !c.CgroupV2 {
		a.Gaps = append(a.Gaps, GapCgroupV2)
	}
	if !c.BPFFramework {
		a.Gaps = append(a.Gaps, GapBPF)
	}
	if !c.NFTSocketCgroup || !c.CgroupV2 {
		a.Gaps = append(a.Gaps, GapNFTCgroup)
	}
	if c.CgroupV2 && c.ResolverInBlock != "" {
		a.Notes = append(a.Notes, NoteResolverInBlock)
	}
	if c.Container != "" {
		a.Notes = append(a.Notes, NoteContainer)
	}
	if c.SystemdVersion >= 257 {
		a.Extras = append(a.Extras, ExtraPrivatePIDs, ExtraStrictControlGroups)
	}
	if len(a.Gaps) > 0 {
		a.Level = LevelReduced
	}
	return a
}

// socketBindEnforced: SocketBindAllow=/SocketBindDeny= take effect only with
// systemd's BPF framework on the unified hierarchy.
func (c Caps) socketBindEnforced() bool { return c.BPFFramework && c.CgroupV2 }

// SocketBindEnforced is socketBindEnforced for the units rendered outside this
// package (a site's scheduled task, R4b): where it is false a SocketBind line
// would be accepted and silently not enforced, so it is not written, and the
// gap bpf_missing says so.
func (c Caps) SocketBindEnforced() bool { return c.socketBindEnforced() }

// AddressBlockEnforced: IPAddressDeny= (the address block, DeniedAddresses)
// takes effect wherever the unified cgroup hierarchy is mounted, with or
// without systemd's BPF framework; it is written only where no name server
// /etc/resolv.conf names lies inside the refused addresses (ResolverInBlock:
// the line has no port and would stop name lookups). It is the one place
// that decides where the line is rendered (Directives, a scheduled task's
// unit), expected (Expected) and brought to that form in units written
// before (the Agent's address block step, in both directions).
func (c Caps) AddressBlockEnforced() bool { return c.CgroupV2 && c.ResolverInBlock == "" }

// EgressEnforced: the SMTP block can be loaded on this host.
func (c Caps) EgressEnforced() bool { return c.NFTSocketCgroup && c.CgroupV2 }

var systemdVersionLine = regexp.MustCompile(`^systemd ([0-9]{2,4})\b`)

// ParseSystemctlVersion reads `systemctl --version`: the major version from
// its first line and whether the feature line names +BPF_FRAMEWORK. A line
// it does not recognise gives version 0 (unknown), never a guess.
func ParseSystemctlVersion(output string) (version int, bpf bool) {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) == 0 {
		return 0, false
	}
	if m := systemdVersionLine.FindStringSubmatch(strings.TrimSpace(lines[0])); m != nil {
		version, _ = strconv.Atoi(m[1])
	}
	for _, line := range lines[1:] {
		for _, field := range strings.Fields(line) {
			if field == "+BPF_FRAMEWORK" {
				bpf = true
			}
		}
	}
	return version, bpf
}
