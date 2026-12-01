package sitesandbox

import "testing"

// Security release (20 November 2026): a Node.js site's port, which nginx
// passes the public to, is never one of this server's own services, the
// service apps' and programs' range or the configured panel port.
func TestNodePortRefusal(t *testing.T) {
	for _, port := range []int{80, 1023, 1923, 2083, 2084, 3306, 5432, 8306, 8891, 10040, 11334, 21000, 34999, 65536} {
		if NodePortRefusal(port) == "" {
			t.Fatalf("port %d was accepted", port)
		}
	}
	for _, port := range []int{NodeAssignMin, 3500, NodeAssignMax, 8080, 40000} {
		if refusal := NodePortRefusal(port); refusal != "" {
			t.Fatalf("port %d: %s", port, refusal)
		}
	}
	if NodePortRefusal(4100, 4100) == "" {
		t.Fatal("the configured panel port was accepted")
	}
	p := programProfile()
	p.Kind, p.Port, p.ExtraPorts = KindNode, 8306, nil
	if err := p.Validate(); err == nil {
		t.Fatal("a Node.js unit for a server service's port was accepted")
	}
	p.Port = NodeAssignMin
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Slice B1, second fix round, point 1: 1924 (the panel's tools' door) is not
// one of the ports that refuse an existing site: a Node.js site that held it
// before keeps its vhost and its limits; only a new choice is refused (the
// panel's own rule, cmd/panel nodeSitePortChoiceRefusal).
func TestNodePortRefusalKeepsASiteOnTheToolsPort(t *testing.T) {
	if refusal := NodePortRefusal(1924, 1923); refusal != "" {
		t.Fatalf("an existing site on 1924 is refused: %s", refusal)
	}
	p := programProfile()
	p.Kind, p.Port, p.ExtraPorts = KindNode, 1924, nil
	if err := p.Validate(); err != nil {
		t.Fatalf("the limits of a site on 1924 are refused: %v", err)
	}
}
