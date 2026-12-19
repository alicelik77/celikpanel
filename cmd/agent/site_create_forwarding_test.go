package main

import (
	"os"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/transport"
)

// 19 December 2026: Add domain's Forwarding choice creates the site
// forwarding in one Agent.CreateSite: the same account, folder and placeholder
// page as a static site (what "add as a website, then change to Forwarding"
// leaves), and a web server file that forwards from its first moment. The
// target goes through the render's own check (services.NormalizeForwardTarget).

type capturedCreation struct {
	calls       []string
	placeholder string
	content     string
	vhost       string
}

func createForTest(t *testing.T, req transport.CreateSiteRequest) (*transport.CreateSiteResponse, capturedCreation) {
	t.Helper()
	home, _ := hostingpath.SiteHome(req.Domain)
	fake := &fakeSiteLifecycle{home: home, failures: map[string]error{}}
	captured := capturedCreation{}
	ops := fake.operations()
	ops.writeFileExclusive = func(path string, content []byte, _ os.FileMode) error {
		captured.placeholder, captured.content = path, string(content)
		return fake.call("write-placeholder")
	}
	ops.applyVhost = func(_ string, config string) error {
		captured.vhost = config
		return fake.call("apply-vhost")
	}
	agent := lifecycleTestAgent(t, fake)
	agent.siteOps = ops
	reply := &transport.CreateSiteResponse{}
	if err := agent.CreateSite(req, reply); err != nil {
		t.Fatal(err)
	}
	captured.calls = fake.calls
	return reply, captured
}

func forwardingCreateRequest(t *testing.T) transport.CreateSiteRequest {
	req := validLifecycleCreateRequest(t)
	req.ProjectType, req.PHPVersion = "forwarding", ""
	req.ForwardTo, req.ForwardCode = "https://target.example/", 302
	return req
}

func TestCreateSiteForwardingMakesTheStaticSitesFolderAndAForwardingFile(t *testing.T) {
	withLifecycleTestBuild(t)
	static := validLifecycleCreateRequest(t)
	static.ProjectType, static.PHPVersion = "static", ""
	staticReply, staticMade := createForTest(t, static)
	if !staticReply.Success {
		t.Fatalf("static: %#v", staticReply)
	}
	reply, made := createForTest(t, forwardingCreateRequest(t))
	if !reply.Success {
		t.Fatalf("forwarding: %#v", reply)
	}
	if strings.Join(made.calls, ",") != strings.Join(staticMade.calls, ",") {
		t.Fatalf("forwarding made other things than a static site:\n%v\n%v", made.calls, staticMade.calls)
	}
	if made.placeholder != staticMade.placeholder || made.content != staticMade.content {
		t.Fatalf("placeholder %q differs from the static site's %q", made.placeholder, staticMade.placeholder)
	}
	if reply.PHPSocket != "" {
		t.Fatalf("a forwarding site got a PHP socket %q", reply.PHPSocket)
	}
	if !strings.Contains(made.vhost, "return 302 https://target.example/$request_uri;") {
		t.Fatalf("the creation file does not forward:\n%s", made.vhost)
	}
	if strings.Contains(made.vhost, "try_files") {
		t.Fatalf("the creation file serves the folder:\n%s", made.vhost)
	}
}

func TestCreateSiteForwardingRefusesAnUnsafeTargetBeforeAnythingIsMade(t *testing.T) {
	withLifecycleTestBuild(t)
	for _, target := range []string{
		"", "https://target.example/a b", "https://target.example/;return 200", "https://target.example/{x}",
		"https://target.example/$host", "https://target.example/\"x", "https://target.example/'x",
		"https://target.example/\\x", "https://target.example/`x", "https://target.example/\nx", "https://user@target.example/",
		"ftp://target.example/", "https://target.example/#part", "https://",
	} {
		req := forwardingCreateRequest(t)
		req.ForwardTo = target
		reply, made := createForTest(t, req)
		if reply.Success || len(made.calls) != 0 {
			t.Fatalf("%q: reply %#v, calls %v", target, reply, made.calls)
		}
	}
	req := forwardingCreateRequest(t)
	req.ForwardCode = 0
	if reply, made := createForTest(t, req); reply.Success || len(made.calls) != 0 {
		t.Fatalf("a kind other than 301 or 302 was accepted: %#v %v", reply, made.calls)
	}
}

func TestCreateSiteOtherTypesIgnoreAForwardingTarget(t *testing.T) {
	withLifecycleTestBuild(t)
	req := validLifecycleCreateRequest(t)
	req.ProjectType, req.PHPVersion = "static", ""
	req.ForwardTo, req.ForwardCode = "https://target.example/", 302
	normalized, vhostReq, rendered, err := lifecycleTestAgent(t, &fakeSiteLifecycle{}).validatedCreateSiteRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	if normalized.ForwardTo != "" || vhostReq.ForwardTo != "" || strings.Contains(rendered.Config, "target.example") {
		t.Fatalf("a static site carried the target: %#v", vhostReq)
	}
}
