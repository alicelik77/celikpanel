package sitesandbox

import (
	"strings"
	"testing"
)

// R3a fix round (3 Dec 2026, L-B2): what a site's own PHP service and its
// tool steps call at their start lives in a helper file and a bind template
// that no earlier release manages.
//
// alpha156Managed is taken from alpha.156's code (release commit f8cd228ce,
// tag v0.1.0-alpha.156): every name its Agent writes, replaces or removes in
// EgressDir (cmd/agent/sandbox_probe.go sandboxNativeFiles: egress.nft,
// egress-guard.sh; cmd/agent/sandbox_helper.go sandboxHelperCopies:
// sandbox-helper, sandbox-task-helper, each written through "<name>.partial")
// and in the unit folder (ensureSandboxBindTemplate: celikpanel-sandbox@.service,
// under D-031 with its pending text beside it). Its other reads of those
// folders (sandbox_probe.go sandboxUnits, node_site_sandbox.go nodeSiteUnits,
// removal_traces.go unitTraces, site_php_form.go) only read; nothing in it
// removes an unknown file there or stops an unknown template's instances.
// Those files, internal/sandboxbind and internal/sitesandbox are byte for
// byte alpha.155's (1eddcbeeb); what alpha.156 added writes elsewhere (the
// database tools' key in /etc/celikpanel and their nginx file in
// /etc/nginx/conf.d).
var alpha156Managed = struct {
	egressDir []string
	unitDir   []string
}{
	egressDir: []string{"egress.nft", "egress-guard.sh", "sandbox-helper", "sandbox-task-helper", "sandbox-helper.partial", "sandbox-task-helper.partial"},
	unitDir:   []string{"celikpanel-sandbox@.service"},
}

func TestTheSitesHelperNamesAreNoEarlierReleases(t *testing.T) {
	if SiteHelperPath != EgressDir+"/"+SiteHelperName || SiteHelperName != "sandbox-site-helper" || SiteBindTemplate != "celikpanel-sitebind@.service" {
		t.Fatalf("the sites' helper names moved: %s, %s", SiteHelperPath, SiteBindTemplate)
	}
	for _, name := range alpha156Managed.egressDir {
		if name == SiteHelperName || strings.HasPrefix(name, SiteHelperName+".") {
			t.Errorf("alpha.156 manages %s in %s", name, EgressDir)
		}
	}
	for _, name := range alpha156Managed.unitDir {
		if name == SiteBindTemplate || strings.HasPrefix(SiteBindTemplate, strings.TrimSuffix(name, "@.service")+"@") {
			t.Errorf("alpha.156 manages the template %s", name)
		}
	}
	// alpha.156's guard (byte for byte alpha.155's) reads a unit's
	// ExecStartPre for its two paths with grep -F: the sites' path must not
	// hold either as a substring.
	for _, earlier := range []string{"argv[]=" + HelperPath + " egress-add ", "argv[]=" + TaskHelperPath + " egress-add "} {
		if strings.Contains("argv[]="+SiteHelperPath+" egress-add ", earlier) {
			t.Errorf("the sites' helper path reads as %s", earlier)
		}
	}
	// Every unit HomeUnit names calls only these, every other unit only
	// alpha.156's own.
	for unit, want := range map[string][2]string{
		"celikphp-12.service":  {"celikpanel-sitebind@celikphp-12.service", SiteHelperPath},
		"celiktool-12.service": {"celikpanel-sitebind@celiktool-12.service", SiteHelperPath},
		"celikapp-12.service":  {"celikpanel-sandbox@celikapp-12.service", HelperPath},
		"celikrt-3.service":    {"celikpanel-sandbox@celikrt-3.service", HelperPath},
	} {
		if BindUnit(unit) != want[0] || HelperFor(unit) != want[1] {
			t.Errorf("%s: bind unit %s helper %s, want %s %s", unit, BindUnit(unit), HelperFor(unit), want[0], want[1])
		}
	}
	// The two templates differ only in the helper copy they call; every
	// other unit's template is byte for byte alpha.156's.
	site, every := SiteBindTemplateText(), BindTemplateText()
	if !strings.Contains(site, "ExecStart="+SiteHelperPath+" bind --unit=%i.service\nExecStop="+SiteHelperPath+" unbind --unit=%i.service\n") ||
		strings.Contains(site, HelperPath+" ") {
		t.Errorf("the sites' bind template does not call the sites' helper alone:\n%s", site)
	}
	if !strings.HasSuffix(every, "[Unit]\nDescription=CelikPanel site sandbox: app folder of %i.service\nPartOf=%i.service\nStopWhenUnneeded=yes\n\n[Service]\nType=oneshot\nRemainAfterExit=yes\nExecStart="+HelperPath+" bind --unit=%i.service\nExecStop="+HelperPath+" unbind --unit=%i.service\n") {
		t.Errorf("every other unit's bind template changed:\n%s", every)
	}
}
