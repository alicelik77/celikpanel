package serviceapps

import (
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestAServiceAppUnitCarriesTheAddressBlockWithoutTheBPFFramework (fix round
// 1 after the reviews of 10 Dec 2026): a service app's unit rendered where
// systemd lacks its BPF framework (Ubuntu 22.04 and 24.04, Debian 12) carries
// the one address block line and no port rule; where a name server lies
// inside the refused addresses it carries no IPAddressDeny= at all.
func TestAServiceAppUnitCarriesTheAddressBlockWithoutTheBPFFramework(t *testing.T) {
	p := n8nParams(t)
	p.Caps = sitesandbox.Caps{SystemdVersion: 255, CgroupV2: true, NFTSocketCgroup: true}
	text, err := RenderUnit(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "\n"+sitesandbox.AddressBlockLine()+"\n") || strings.Count(text, "IPAddressDeny=") != 1 {
		t.Fatalf("the unit lacks the one address block line:\n%s", text)
	}
	if strings.Contains(text, "SocketBind") {
		t.Fatalf("a port rule without the framework:\n%s", text)
	}
	p.Caps.ResolverInBlock = "169.254.169.254"
	text, err = RenderUnit(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(text, "IPAddressDeny=") {
		t.Fatalf("a resolver inside the refused addresses, yet the unit blocks them:\n%s", text)
	}
}
