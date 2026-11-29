package dbremote

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// The boot ordering proof of alpha.151 (an ordering-graph test over the
// rendered directives; `systemd-analyze verify` was run on the same files in
// the test guest by hand, see the PR). The stand-in units in
// testdata/bootorder carry the ordering the alpha.150 lab's Debian 13 image
// has (cloud-init on systemd-networkd: cloud-init-network.service after
// systemd-networkd-wait-online.service and before sysinit.target;
// evidence a2-A-cloudinit.txt) and Ubuntu 24.04's name of the same stage
// (cloud-init.service).
//
// The graph applies systemd's ordering rules that matter here
// (systemd.unit(5), systemd.service(5), systemd.timer(5), systemd.target(5)):
//   - After=/Before= as written, between units of the boot;
//   - a timer is ordered before the unit it starts (Unit=, else its own
//     name's .service), whatever its default dependencies;
//   - default dependencies, unless DefaultDependencies=no: a service after
//     sysinit.target and basic.target, before shutdown.target; a timer after
//     sysinit.target, before timers.target and shutdown.target (and after
//     time-set.target and time-sync.target with OnCalendar=); a target after
//     each unit it Wants=/Requires= (also through that unit's WantedBy=),
//     when that unit has default dependencies too and the target is not
//     already ordered before it.

type bootUnit struct {
	name     string
	noDeps   bool
	after    []string
	before   []string
	wants    []string
	wanted   []string
	starts   string
	calendar bool
}

func parseBootUnit(name, text string) bootUnit {
	u := bootUnit{name: name}
	section := ""
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			section = line
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		fields := strings.Fields(value)
		switch section + key {
		case "[Unit]DefaultDependencies":
			u.noDeps = UnitTurnsOffDefaultDependencies("[Unit]\n" + line + "\n")
		case "[Unit]After":
			u.after = append(u.after, fields...)
		case "[Unit]Before":
			u.before = append(u.before, fields...)
		case "[Unit]Wants", "[Unit]Requires", "[Unit]BindsTo":
			u.wants = append(u.wants, fields...)
		case "[Install]WantedBy", "[Install]RequiredBy":
			u.wanted = append(u.wanted, fields...)
		case "[Timer]Unit":
			u.starts = value
		case "[Timer]OnCalendar":
			u.calendar = true
		}
	}
	if strings.HasSuffix(name, ".timer") && u.starts == "" {
		u.starts = strings.TrimSuffix(name, ".timer") + ".service"
	}
	return u
}

// bootOrderEdges answers, for each unit, the units that must start before it.
func bootOrderEdges(units map[string]bootUnit) map[string]map[string]bool {
	afterOf := map[string]map[string]bool{}
	order := func(first, then string) {
		if _, ok := units[first]; !ok {
			return
		}
		if _, ok := units[then]; !ok {
			return
		}
		if afterOf[then] == nil {
			afterOf[then] = map[string]bool{}
		}
		afterOf[then][first] = true
	}
	for _, u := range units {
		for _, a := range u.after {
			order(a, u.name)
		}
		for _, b := range u.before {
			order(u.name, b)
		}
		if strings.HasSuffix(u.name, ".timer") {
			order(u.name, u.starts)
		}
		if u.noDeps {
			continue
		}
		switch {
		case strings.HasSuffix(u.name, ".service"):
			order("sysinit.target", u.name)
			order("basic.target", u.name)
			order(u.name, "shutdown.target")
		case strings.HasSuffix(u.name, ".timer"):
			order("sysinit.target", u.name)
			order(u.name, "timers.target")
			order(u.name, "shutdown.target")
			if u.calendar {
				order("time-set.target", u.name)
				order("time-sync.target", u.name)
			}
		}
	}
	// A target after the units it wants (both with default dependencies).
	for _, target := range units {
		if !strings.HasSuffix(target.name, ".target") || target.noDeps {
			continue
		}
		var wanted []string
		wanted = append(wanted, target.wants...)
		for _, u := range units {
			for _, w := range u.wanted {
				if w == target.name {
					wanted = append(wanted, u.name)
				}
			}
		}
		for _, name := range wanted {
			u, ok := units[name]
			if !ok || u.noDeps || afterOf[name][target.name] {
				continue
			}
			order(name, target.name)
		}
	}
	return afterOf
}

// bootOrderCycle answers one ordering cycle (its units in order), or nil.
func bootOrderCycle(units map[string]bootUnit) []string {
	afterOf := bootOrderEdges(units)
	names := make([]string, 0, len(units))
	for name := range units {
		names = append(names, name)
	}
	sort.Strings(names)
	const white, grey, black = 0, 1, 2
	color := map[string]int{}
	var stack []string
	var cycle []string
	var visit func(string) bool
	visit = func(n string) bool {
		color[n] = grey
		stack = append(stack, n)
		deps := make([]string, 0, len(afterOf[n]))
		for d := range afterOf[n] {
			deps = append(deps, d)
		}
		sort.Strings(deps)
		for _, d := range deps {
			switch color[d] {
			case grey:
				for i := len(stack) - 1; i >= 0; i-- {
					if stack[i] == d {
						cycle = append([]string(nil), stack[i:]...)
						return true
					}
				}
			case white:
				if visit(d) {
					return true
				}
			}
		}
		stack = stack[:len(stack)-1]
		color[n] = black
		return false
	}
	for _, n := range names {
		if color[n] == white && visit(n) {
			return cycle
		}
	}
	return nil
}

func loadStandIns(t *testing.T, dirs ...string) map[string]bootUnit {
	t.Helper()
	units := map[string]bootUnit{}
	for _, dir := range dirs {
		entries, err := os.ReadDir(filepath.Join("testdata", "bootorder", dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			raw, err := os.ReadFile(filepath.Join("testdata", "bootorder", dir, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			units[e.Name()] = parseBootUnit(e.Name(), string(raw))
		}
	}
	return units
}

func withUnits(base map[string]bootUnit, files map[string]string) map[string]bootUnit {
	out := map[string]bootUnit{}
	for name, u := range base {
		out[name] = u
	}
	for name, text := range files {
		out[name] = parseBootUnit(name, text)
	}
	return out
}

func filterPair(t *testing.T, timer string) map[string]string {
	t.Helper()
	unit, err := NFTUnit("/usr/sbin/nft")
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{NFTUnitName: unit, NFTTimerName: timer}
}

// TestTheEarlierFilterTimerClosesTheLabsOrderingCycle reproduces the lab:
// the alpha.129 timer with the filter's service and cloud-init's ordering
// forms exactly the cycle the journal named.
func TestTheEarlierFilterTimerClosesTheLabsOrderingCycle(t *testing.T) {
	for _, c := range []struct{ dir, cloudInit string }{{"debian13", "cloud-init-network.service"}, {"ubuntu2404", "cloud-init.service"}} {
		t.Run(c.dir, func(t *testing.T) {
			units := withUnits(loadStandIns(t, "common", c.dir), filterPair(t, NFTTimerAlpha129))
			cycle := bootOrderCycle(units)
			if cycle == nil {
				t.Fatal("no ordering cycle with the earlier timer: the stand-ins do not reproduce the lab")
			}
			joined := " " + strings.Join(cycle, " ") + " "
			for _, want := range []string{"sysinit.target", NFTTimerName, NFTUnitName, "network-pre.target", "systemd-networkd.service", "systemd-networkd-wait-online.service", c.cloudInit} {
				if !strings.Contains(joined, " "+want+" ") {
					t.Fatalf("the cycle %v does not run through %s", cycle, want)
				}
			}
		})
	}
}

// TestTheFilterTimerHasNoOrderingCycleAtBoot is the correction, together with
// every other timer pair the product writes whose service runs early or
// close to the network (the site sandbox's SMTP egress guard: after
// network-pre.target, default dependencies).
func TestTheFilterTimerHasNoOrderingCycleAtBoot(t *testing.T) {
	for _, dir := range []string{"debian13", "ubuntu2404"} {
		t.Run(dir, func(t *testing.T) {
			base := loadStandIns(t, "common", dir)
			if cycle := bootOrderCycle(base); cycle != nil {
				t.Fatalf("the stand-ins alone have a cycle: %v", cycle)
			}
			files := filterPair(t, NFTTimer())
			files["celikpanel-egress-guard.service"] = sitesandbox.EgressGuardServiceText()
			files["celikpanel-egress-guard.timer"] = sitesandbox.EgressGuardTimerText()
			if cycle := bootOrderCycle(withUnits(base, files)); cycle != nil {
				t.Fatalf("ordering cycle: %v", cycle)
			}
			// The service is still ordered before the network: the filter is
			// loaded before an engine can be reached.
			edges := bootOrderEdges(withUnits(base, files))
			if !edges["network-pre.target"][NFTUnitName] || !edges[NFTUnitName][NFTTimerName] {
				t.Fatal("the filter's service lost its place before network-pre.target")
			}
		})
	}
}

// TestTheTimerTextsAreClassifiedByWhoWroteThem: only a byte-identical earlier
// text is CelikPanel's to replace.
func TestTheTimerTextsAreClassifiedByWhoWroteThem(t *testing.T) {
	for _, c := range []struct {
		name, text, want string
	}{
		{"current", NFTTimer(), NFTTimerCurrent},
		{"alpha.129", NFTTimerAlpha129, NFTTimerEarlier},
		{"owner: one more line", NFTTimerAlpha129 + "# mine\n", NFTTimerOwnerCycle},
		{"owner: other interval", strings.Replace(NFTTimerAlpha129, "OnUnitActiveSec=30s", "OnUnitActiveSec=60s", 1), NFTTimerOwnerCycle},
		{"owner: corrected it", strings.Replace(NFTTimerAlpha129, "[Unit]\n", "[Unit]\nDefaultDependencies=false\n", 1), NFTTimerOwnerSafe},
		{"owner: turned it back on", strings.Replace(NFTTimerAlpha129, "[Unit]\n", "[Unit]\nDefaultDependencies=no\nDefaultDependencies=yes\n", 1), NFTTimerOwnerCycle},
		{"owner: in the wrong section", strings.Replace(NFTTimerAlpha129, "[Timer]\n", "[Timer]\nDefaultDependencies=no\n", 1), NFTTimerOwnerCycle},
		// Fix round (review finding 5): an empty file, or a symlink to
		// /dev/null read through, is what systemd loads as masked: the
		// owner's decision, no cycle.
		{"empty (masked)", "", NFTTimerMasked},
		{"only blank lines", "\n\n", NFTTimerOwnerCycle},
		// Second fix round (review finding 2a): default dependencies off,
		// but still ordered after the boot's early targets (or anything).
		{"owner: off, but After=sysinit.target", strings.Replace(NFTTimerAlpha129, "[Unit]\n", "[Unit]\nDefaultDependencies=no\nAfter=sysinit.target\n", 1), NFTTimerOwnerCycle},
		{"owner: off, but After= something else", strings.Replace(NFTTimerAlpha129, "[Unit]\n", "[Unit]\nDefaultDependencies=no\nAfter = network-online.target\n", 1), NFTTimerOwnerCycle},
		{"owner: off, an After= only in a comment", strings.Replace(NFTTimerAlpha129, "[Unit]\n", "[Unit]\nDefaultDependencies=no\n# After=sysinit.target\n", 1), NFTTimerOwnerSafe},
		// (2b): systemd joins a line ending in a backslash with the next
		// one: "Description=x \" + "DefaultDependencies=no" is one
		// Description, so the default dependencies stay on.
		{"owner: the line is joined to the one before", strings.Replace(NFTTimerAlpha129, "[Unit]\nDescription=CelikPanel remote database access filter guard\n", "[Unit]\nDescription=x \\\nDefaultDependencies=no\n", 1), NFTTimerOwnerCycle},
		{"owner: off, a backslash at the end elsewhere", strings.Replace(NFTTimerAlpha129, "[Unit]\n", "[Unit]\nDefaultDependencies=no\n", 1) + "# end \\  \n", NFTTimerOwnerCycle},
	} {
		if got := ClassifyNFTTimer([]byte(c.text)); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
	// A drop-in's last assignment.
	for _, c := range []struct {
		text     string
		set, off bool
	}{
		{"[Unit]\nDefaultDependencies=no\n", true, true},
		{"[Unit]\nDefaultDependencies=no\nDefaultDependencies=yes\n", true, false},
		{"[Timer]\nDefaultDependencies=no\n", false, false},
		{"[Unit]\nDescription=x\n", false, false},
		{"[Unit]\nDefaultDependencies=maybe\n", true, false},
	} {
		if set, off := UnitDefaultDependencies(c.text); set != c.set || off != c.off {
			t.Errorf("%q: set %v off %v", c.text, set, off)
		}
	}
	// What may still order a text after something (UnitMayOrderAfter).
	for text, want := range map[string]bool{
		"[Unit]\nDefaultDependencies=no\n":                         false,
		"[Unit]\nAfter=sysinit.target\n":                           true,
		"[Unit]\nAfter=\n":                                         true,
		"[Timer]\nAfter=x.target\n":                                true,
		"[Unit]\n; After=x.target\n":                               false,
		"[Unit]\nDescription=x \\\nDefaultDependencies=no\n":       true,
		"[Unit]\r\nDescription=x \\\r\nDefaultDependencies=no\r\n": true,
		"[Unit]\nBefore=shutdown.target\n":                         false,
	} {
		if got := UnitMayOrderAfter(text); got != want {
			t.Errorf("UnitMayOrderAfter(%q) = %v", text, got)
		}
	}
	// CelikPanel's current text is still "current" (byte comparison).
	if UnitMayOrderAfter(NFTTimer()) {
		t.Error("the current text may order the timer after something")
	}
	// The earlier text is pinned to what alpha.129..alpha.150 rendered
	// (NFTTimer() of 8508b6908, hashed there): it must never be edited.
	if sum := sha256.Sum256([]byte(NFTTimerAlpha129)); hex.EncodeToString(sum[:]) != "f8443b2e452f97cc9aa5545db039dc1c42fe8445e3c8e1f762b644071832b9be" {
		t.Fatal("NFTTimerAlpha129 is no longer the text alpha.129 to alpha.150 wrote")
	}
	timer := NFTTimer()
	for _, want := range []string{"DefaultDependencies=no\n", "Conflicts=shutdown.target\n", "Before=shutdown.target\n", "OnBootSec=30s\n", "OnUnitActiveSec=30s\n", "Unit=" + NFTUnitName + "\n", "WantedBy=timers.target\n"} {
		if !strings.Contains(timer, want) {
			t.Errorf("the timer lacks %q", want)
		}
	}
}
