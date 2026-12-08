package sitesandbox

import (
	"strings"
	"testing"
)

// alpha.157 ninth fix round (the lab's second run, gate g4, 4 Dec 2026): a
// site's document folders are set-group-ID, and PHP applications make new
// folders with their parent's mode (WordPress's uploads); RestrictSUIDSGID=
// refuses every such mkdir. The PHP kind (a site's own PHP service and, by
// the same render, its tool steps) no longer carries the line; every other
// kind keeps it, in the same place, and the proof follows the render.

func setgidKindProfile(kind Kind, c Caps) Profile {
	if kind == KindPHP {
		p := phpKindProfile()
		p.Level = Assess(c).Level
		return p
	}
	p := programProfile()
	p.Kind, p.Level = kind, Assess(c).Level
	if kind == KindNode {
		// A Node.js site's port is one the panel gives Node.js sites.
		p.Port, p.ExtraPorts = NodeAssignMin, nil
	}
	return p
}

func TestOnlyThePHPKindRendersNoRestrictSUIDSGID(t *testing.T) {
	for _, version := range transientSystemdVersions {
		for _, caps := range []Caps{fullCaps(version), {SystemdVersion: version, CgroupV2: true, NFTSocketCgroup: true}} {
			for _, kind := range []Kind{KindServiceApp, KindPython, KindProgram, KindNode, KindPHP} {
				p := setgidKindProfile(kind, caps)
				for form, render := range map[string]func(Profile, Caps) ([]string, error){"unit": Directives, "transient": TransientDirectives} {
					lines, err := render(p, caps)
					if err != nil {
						t.Fatalf("%d %s %s: %v", version, kind, form, err)
					}
					at, count := -1, 0
					for i, line := range lines {
						if strings.HasPrefix(line, "RestrictSUIDSGID") {
							at, count = i, count+1
						}
					}
					// The rest of the account's boundary is every kind's.
					for _, want := range []string{"NoNewPrivileges=yes", "CapabilityBoundingSet=", "AmbientCapabilities=", "SystemCallFilter=" + SyscallDeny} {
						if !has(lines, want) {
							t.Errorf("%d %s %s: %s is missing", version, kind, form, want)
						}
					}
					if kind == KindPHP {
						if count != 0 {
							t.Errorf("%d %s %s: the php kind carries %q", version, kind, form, lines[at])
						}
						continue
					}
					// Every other kind: the one line, where it always was
					// (between PrivateIPC= and RestrictRealtime=).
					if count != 1 || lines[at] != "RestrictSUIDSGID=yes" || at == 0 || lines[at-1] != "PrivateIPC=yes" ||
						at+1 >= len(lines) || lines[at+1] != "RestrictRealtime=yes" {
						t.Errorf("%d %s %s: RestrictSUIDSGID=yes is not in its place (%d lines at %d): %q", version, kind, form, count, at, lines)
					}
				}
			}
		}
	}
}

// The tool step takes the PHP kind's render: neither its sandbox nor its
// systemd-run arguments carry the line; the property stays known to the
// transient table (the other kinds' transient units pass it).
func TestTheToolStepHasNoRestrictSUIDSGID(t *testing.T) {
	for _, version := range transientSystemdVersions {
		caps := fullCaps(version)
		s := toolStepFor(caps)
		lines, err := ToolDirectives(s, caps)
		if err != nil {
			t.Fatalf("%d: %v", version, err)
		}
		args, err := ToolRunArgs(s, caps)
		if err != nil {
			t.Fatalf("%d: %v", version, err)
		}
		if text := strings.Join(lines, "\n") + "\n" + strings.Join(args, "\n"); strings.Contains(text, "RestrictSUIDSGID") ||
			!strings.Contains(text, "\n--property=NoNewPrivileges=yes\n") {
			t.Errorf("%d: the tool step carries RestrictSUIDSGID or lost NoNewPrivileges:\n%s", version, text)
		}
		if why := TransientPropertyRefusal("RestrictSUIDSGID=yes", version); why != "" {
			t.Errorf("%d: %s", version, why)
		}
	}
}

// showOf is a `systemctl show` of the unit as rendered: every expected value
// in the form systemd prints it, with one property changed.
func showOf(e map[string]Expectation, name, value string) string {
	text := ""
	for property, want := range e {
		v := want.Value
		switch {
		case len(want.Either) > 0:
			v = want.Either[0]
		case want.Contains:
			v = "{ path=/x ; " + strings.Join(append([]string{want.Value}, want.Also...), " ; } { path=/x ; ") + " ; }"
		}
		if property == name {
			v = value
		}
		text += property + "=" + v + "\n"
	}
	return text
}

func TestTheProofExpectsRestrictSUIDSGIDByKind(t *testing.T) {
	chain := "chain output {\n\ttcp dport 25 socket cgroupv2 level 2 @smtp_blocked counter reject\n}\n"
	for _, caps := range []Caps{fullCaps(255), fullCaps(257), {SystemdVersion: 255, CgroupV2: true, NFTSocketCgroup: true}} {
		for _, c := range []struct {
			kind  Kind
			shows string
			ok    bool
		}{
			{KindPHP, "no", true},
			{KindPHP, "yes", false},
			{KindNode, "yes", true},
			{KindNode, "no", false},
			{KindProgram, "no", false},
		} {
			p := setgidKindProfile(c.kind, caps)
			if c.kind == KindNode {
				p = nodeProfile()
				p.Level = Assess(caps).Level
			}
			e := Expected(p, caps, p.Unit)
			want := "yes"
			if c.kind == KindPHP {
				want = "no"
			}
			if got := e["RestrictSUIDSGID"]; got.Value != want || got.Contains || len(got.Either) > 0 {
				t.Fatalf("%+v %s: the proof expects %+v", caps, c.kind, got)
			}
			cgroup := e["ControlGroup"].Value
			in := ProofInput{Unit: p.Unit, Profile: p, Caps: caps, Show: showOf(e, "RestrictSUIDSGID", c.shows),
				SetElements: []string{strings.TrimPrefix(cgroup, "/")}, OutputChain: chain}
			if p.Port != 0 {
				in.Listen = &ListenProof{Serving: true}
			}
			r := Prove(in)
			if c.ok && !r.OK {
				t.Errorf("%+v %s showing RestrictSUIDSGID=%s refused: %+v", caps, c.kind, c.shows, r)
			}
			if !c.ok && (r.OK || r.Code != ProofProperty || !strings.Contains(r.Detail, "RestrictSUIDSGID")) {
				t.Errorf("%+v %s showing RestrictSUIDSGID=%s not refused at the property: %+v", caps, c.kind, c.shows, r)
			}
		}
	}
}
