//go:build linux

package sandboxbind

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

// Part D of the database tool's join (docs/DBMANAGER-JOIN-DESIGN.md, 11
// December 2026): the helper's egress-add and egress-remove take the tool's
// instance, celikpanel-dbmanager@<subscription>.service, in exactly its own
// slice; nothing else of the helper takes its name.

const dbmUnit = "celikpanel-dbmanager@7.service"

// TestEgressTakesTheToolsInstanceInItsOwnSlice: its own cgroup line in the
// tool's slice is taken without asking systemd; systemd's answer is taken
// only when it names that slice; anywhere else (the system slice, a site's
// slice, deeper) is a place refusal before nft adds anything; without an
// answer the tool's own slice is tried, and nft refuses it for an instance
// that runs elsewhere, so the instance does not start.
func TestEgressTakesTheToolsInstanceInItsOwnSlice(t *testing.T) {
	own := "/celikpanel_dbmanager.slice/" + dbmUnit
	element := `{ "celikpanel_dbmanager.slice/` + dbmUnit + `" }`
	inOwn := map[string]bool{"celikpanel_dbmanager.slice/" + dbmUnit: true}
	asked := 0
	setup := func(self string, systemd string, systemdErr error, exists map[string]bool) (*tree, Helper, *bytes.Buffer) {
		tr := newTree(t)
		h := tr.helper(tr.uid)
		log := &bytes.Buffer{}
		h.Log = log
		h.SelfCgroup = func() (string, error) { return self, nil }
		h.ControlGroup = func(string) (string, error) { asked++; return systemd, systemdErr }
		h.NFT = fakeKernelNFT(tr, exists)
		return tr, h, log
	}
	down := errors.New("systemctl show: Failed to connect to bus: Connection refused")

	// Its own cgroup line in its own slice.
	asked = 0
	tr, h, quiet := setup(own, "", down, inOwn)
	if err := h.EgressAdd(dbmUnit); err != nil || asked != 0 || quiet.Len() != 0 ||
		strings.Join(tr.nft, "|") != "-f /usr/lib/celikpanel-sandbox/egress.nft|add element inet celikpanel_egress smtp_blocked "+element {
		t.Fatalf("own cgroup: %v asked=%d %q %s", err, asked, tr.nft, quiet)
	}
	if err := h.EgressRemove(dbmUnit); err != nil || tr.nft[len(tr.nft)-1] != "delete element inet celikpanel_egress smtp_blocked "+element {
		t.Fatalf("remove: %v %q", err, tr.nft)
	}

	// Its own line elsewhere: systemd is asked, and its answer decides.
	for _, self := range []string{"/system.slice/" + dbmUnit, "/celiksite_5.slice/" + dbmUnit, own + "/sub", "/", ""} {
		asked = 0
		tr, h, said := setup(self, own, nil, inOwn)
		if err := h.EgressAdd(dbmUnit); err != nil || asked != 1 || !strings.Contains(strings.Join(tr.nft, "|"), element) ||
			!strings.Contains(said.String(), "is not its one place, "+own) {
			t.Fatalf("own line %q: %v asked=%d %q %s", self, err, asked, tr.nft, said)
		}
	}
	var place *PlaceError
	for _, named := range []string{"/system.slice/" + dbmUnit, "/celiksite_5.slice/" + dbmUnit, own + "/sub", "/user.slice/" + dbmUnit} {
		tr, h, _ := setup("/", named, nil, map[string]bool{strings.TrimPrefix(named, "/"): true})
		if err := h.EgressAdd(dbmUnit); !errors.As(err, &place) || len(tr.nft) != 0 {
			t.Fatalf("systemd names %q: %v %q", named, err, tr.nft)
		}
	}

	// systemd cannot be asked: the tool's own slice, which nft refuses for an
	// instance that does not run there.
	tr, h, log := setup("/", "", down, inOwn)
	if err := h.EgressAdd(dbmUnit); err != nil || !strings.Contains(strings.Join(tr.nft, "|"), element) ||
		!strings.Contains(log.String(), "adds it in its own slice") {
		t.Fatalf("systemd down, own slice: %v %q %s", err, tr.nft, log)
	}
	log.Reset()
	if err := h.EgressRemove(dbmUnit); err != nil || !strings.Contains(log.String(), "removes its own slice's element") {
		t.Fatalf("systemd down, remove: %v %s", err, log)
	}
	tr, h, _ = setup("/", "", down, map[string]bool{"system.slice/" + dbmUnit: true})
	if err := h.EgressAdd(dbmUnit); !errors.As(err, &place) || strings.Contains(strings.Join(tr.nft, "|"), "add element") {
		t.Fatalf("systemd down, instance elsewhere: %v %q", err, tr.nft)
	}
	// The system slice's element is never used for the tool's instance.
	for _, c := range tr.nft {
		if strings.Contains(c, "system.slice/") {
			t.Fatalf("the system slice's element: %q", tr.nft)
		}
	}
}

// TestEgressRefusesLookAlikesOfTheToolsInstance: names that only look like
// an instance are refused before any nft command.
func TestEgressRefusesLookAlikesOfTheToolsInstance(t *testing.T) {
	for _, unit := range []string{
		"celikpanel-dbmanager@07.service", "celikpanel-dbmanager@0.service", "celikpanel-dbmanager@7x.service",
		"celikpanel-dbmanager@10000000000000000.service", "celikpanel-dbmanager-http@7.service",
		"celikpanel-dbmanager@7.socket", "celikpanel-dbmanager.service", "celikpanel-dbmanager@%i.service",
	} {
		tr := newTree(t)
		h := tr.helper(tr.uid)
		h.SelfCgroup = func() (string, error) { return "/celikpanel_dbmanager.slice/" + unit, nil }
		if err := h.EgressAdd(unit); err == nil || len(tr.nft) != 0 {
			t.Fatalf("%q: %v %q", unit, err, tr.nft)
		}
		if err := h.EgressRemove(unit); err == nil || len(tr.nft) != 0 {
			t.Fatalf("%q removed: %v %q", unit, err, tr.nft)
		}
	}
}

// TestOnlyTheEgressCommandsTakeTheToolsInstance: bind, unbind and the bind
// unit's start refuse the tool's name, as before part D.
func TestOnlyTheEgressCommandsTakeTheToolsInstance(t *testing.T) {
	tr := newTree(t)
	h := tr.helper(tr.uid)
	if err := h.Bind(dbmUnit); err == nil {
		t.Fatal("bind took the tool's instance")
	}
	if err := h.Stop(dbmUnit); err == nil {
		t.Fatal("unbind took the tool's instance")
	}
	req := startReq()
	req.Unit = dbmUnit
	if err := h.Start(req); err == nil || len(tr.mounter.bound) != 0 {
		t.Fatal("a start took the tool's instance")
	}
	for _, c := range []struct {
		command, unit string
		want          bool
	}{
		{"egress-add", dbmUnit, true},
		{"egress-remove", dbmUnit, true},
		{"egress-add", "celikrt-5.service", true},
		{"egress-add", "celikpanel-dbmanager@07.service", false},
		{"egress-add", "celikpanel-dbmanager-control@7.service", false},
		{"bind", dbmUnit, false},
		{"unbind", dbmUnit, false},
		{"bind", "celikrt-5.service", true},
		{"unbind", "celikrt-5.service", true},
		{"php-socket-lock", dbmUnit, false},
		{"ftp-bind", dbmUnit, false},
	} {
		if got := unitAccepted(c.command, c.unit); got != c.want {
			t.Errorf("unitAccepted(%q, %q) = %v", c.command, c.unit, got)
		}
	}
	// The command line: bind and unbind of the tool's name are usage errors
	// (status 2) before anything runs.
	keep := os.Environ()
	defer func() {
		for _, kv := range keep {
			if k, v, ok := strings.Cut(kv, "="); ok {
				os.Setenv(k, v)
			}
		}
	}()
	var out bytes.Buffer
	for _, command := range []string{"bind", "unbind"} {
		if code := Main([]string{command, "--unit=" + dbmUnit}, &out); code != 2 {
			t.Fatalf("%s of the tool's instance: %d", command, code)
		}
	}
	if code := Main([]string{"egress-add", "--unit=celikpanel-dbmanager@07.service"}, &out); code != 2 {
		t.Fatalf("egress-add of a look-alike: %d", code)
	}
}

// TestEgressGuidanceForTheToolsInstance: a refused start of an instance says
// its one place and how work resumes, in English and Turkish.
func TestEgressGuidanceForTheToolsInstance(t *testing.T) {
	lines := egressGuidance(dbmUnit)
	if len(lines) != 2 {
		t.Fatalf("%q", lines)
	}
	for _, want := range []string{"systemctl show -p ControlGroup,Slice " + dbmUnit, "/celikpanel_dbmanager.slice/" + dbmUnit, "administrator", "opens the database tool again from the panel"} {
		if !strings.Contains(lines[0], want) {
			t.Fatalf("English lacks %q: %s", want, lines[0])
		}
	}
	for _, want := range []string{"systemctl show -p ControlGroup,Slice " + dbmUnit, "/celikpanel_dbmanager.slice/" + dbmUnit, "Sunucu yöneticisi", "veritabanı aracını panelden yeniden açar"} {
		if !strings.Contains(lines[1], want) {
			t.Fatalf("Turkish lacks %q: %s", want, lines[1])
		}
	}
	if strings.Contains(strings.Join(lines, " "), "celiksite_") {
		t.Fatal("the tool's guidance names a site's slice")
	}
	// A site's unit keeps its own words.
	if site := egressGuidance("celikrt-5.service"); !strings.Contains(site[0], "/system.slice/celikrt-5.service") {
		t.Fatalf("%q", site)
	}
}
