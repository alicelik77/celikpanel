package sandboxbind

import (
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestEgressAddFailuresOfTheToolSayWhoActs (fix round 1 of the database
// tool's part D, review B SHOULD FIX 2): every failure of egress-add for the
// tool's instance prints guidance in English and Turkish: a table that
// cannot be loaded names its file and the check the administrator runs,
// any other failure the command that shows the block, a place error the
// place; each says the next Open starts the instance again by itself. A
// site's unit keeps its place guidance and nothing else.
func TestEgressAddFailuresOfTheToolSayWhoActs(t *testing.T) {
	const unit = "celikpanel-dbmanager@7.service"
	h := Helper{NFT: func(args ...string) error {
		if args[0] == "-f" {
			return errors.New("exit status 1: Error: Could not process rule: No such file or directory")
		}
		return nil
	}, SelfCgroup: func() (string, error) { return sitesandbox.DBManagerInstanceControlGroup(unit), nil }}
	loadErr := h.EgressAdd(unit)
	var load *LoadError
	if !errors.As(loadErr, &load) {
		t.Fatalf("a table that does not load: %v", loadErr)
	}
	for _, c := range []struct {
		name string
		err  error
		want []string
	}{
		{"load", loadErr, []string{"nft -c -f " + sitesandbox.EgressFile, "next Open", "bir sonraki açılışı"}},
		{"other", errors.New("the unit's cgroup could not be added: netlink: Error: interrupted"), []string{"nft list table inet " + sitesandbox.EgressTable, "next Open", "bir sonraki açılışı"}},
		{"place", &PlaceError{Unit: unit, Detail: "elsewhere"}, []string{"systemctl show -p ControlGroup,Slice " + unit, "opens the database tool again", "yeniden açar"}},
	} {
		lines := egressAddGuidance(unit, c.err)
		if len(lines) != 2 || !strings.Contains(lines[0], unit) || !strings.Contains(lines[1], unit) {
			t.Fatalf("%s: %q", c.name, lines)
		}
		all := strings.Join(lines, "\n")
		for _, want := range c.want {
			if !strings.Contains(all, want) {
				t.Fatalf("%s lacks %q: %q", c.name, want, lines)
			}
		}
		if !strings.Contains(lines[0], "administrator") || !strings.Contains(lines[1], "yönetici") {
			t.Fatalf("%s: who acts is not said: %q", c.name, lines)
		}
	}
	if lines := egressAddGuidance("celikrt-5.service", loadErr); lines != nil {
		t.Fatalf("a site's unit got the tool's words: %q", lines)
	}
	if lines := egressAddGuidance("celikrt-5.service", &PlaceError{Unit: "celikrt-5.service"}); len(lines) != 2 || !strings.Contains(lines[0], "/system.slice/celikrt-5.service") {
		t.Fatalf("a site's place guidance changed: %q", lines)
	}
}
