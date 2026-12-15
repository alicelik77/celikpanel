package main

import (
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
)

// TestTheAddressBlockStepKeepsTheLoginsHiddenPath (13 Dec 2026): a unit in
// the form this release renders it ends its one InaccessiblePaths= line with
// the logins' hidden path (sitesandbox.LoginJailsHidden), and the proof
// refuses a unit without it. The address block's step after every start of
// the Agent takes its line out where a resolver lies inside the refused
// addresses and puts it back when it leaves; both keep that line word for
// word, so the step never makes a unit of this release fail its proof.
func TestTheAddressBlockStepKeepsTheLoginsHiddenPath(t *testing.T) {
	h := newAddressBlockHost(t)
	hiding := func(unit string) string {
		body := strings.Replace(oldUnitBody(unit, sitesandbox.Generation), "\nInaccessiblePaths=-/run/celikpanel -/root\n",
			"\nInaccessiblePaths=-/run/celikpanel -/root -"+sitesandbox.LoginJailsHidden+"\n", 1)
		if !strings.Contains(body, " -"+sitesandbox.LoginJailsHidden+"\n") {
			t.Fatalf("%s: the fixture lost its InaccessiblePaths= line", unit)
		}
		return body
	}
	phpUnit := services.PerSitePHPUnit(12)
	plain := map[string]string{
		"celikrt-5.service":  hiding("celikrt-5"),
		"celikapp-7.service": hiding("celikapp-7"),
		phpUnit:              hiding("celikphp-12"),
	}
	paths := map[string]string{}
	for unit, body := range plain {
		carrying, err := unitBodyWithAddressBlock(body)
		if err != nil {
			t.Fatal(err)
		}
		dir := h.units
		if unit == phpUnit {
			dir = h.php
		}
		paths[unit] = writeAddressBlockUnit(t, dir, unit, siteUnitSeal(unit, carrying))
	}

	off := addAddressBlockToSiteUnits(addressBlockResolverCaps())
	if off == nil || !off.Off || off.Removed != 3 {
		t.Fatalf("off = %+v", off)
	}
	for unit, body := range plain {
		if got := readAddressBlockUnit(t, paths[unit]); got != siteUnitSeal(unit, body) {
			t.Fatalf("%s: the line's removal changed more than the line:\n%s", unit, got)
		}
	}

	back := addAddressBlockToSiteUnits(cgroupCaps())
	if back == nil || back.Off || back.Added != 3 {
		t.Fatalf("back = %+v", back)
	}
	for unit, body := range plain {
		text := readAddressBlockUnit(t, paths[unit])
		got, ours := siteUnitSealedBody(unit, text)
		if !ours {
			t.Fatalf("%s: the seal no longer verifies", unit)
		}
		want := "\nInaccessiblePaths=-/run/celikpanel -/root -" + sitesandbox.LoginJailsHidden + "\n" + sitesandbox.AddressBlockLine() + "\n"
		if !strings.Contains(got, want) || strings.Replace(got, sitesandbox.AddressBlockLine()+"\n", "", 1) != body {
			t.Fatalf("%s: the line did not come back right after the hidden paths, or more changed:\n%s", unit, got)
		}
	}
}
