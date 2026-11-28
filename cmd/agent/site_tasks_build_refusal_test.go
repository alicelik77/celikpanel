package main

import (
	"net"
	"net/rpc"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestEveryTasksChangeCodesTheBuildRefusal (alpha.150 fourth fix round,
// review finding 6): with the panel and this Agent on different builds, the
// move, the undo and the rebuild of a site's task file are refused with the
// code "build", over the real transport, so that the screens word it (the
// rebuild was uncoded and its screen showed the Agent's English).
func TestEveryTasksChangeCodesTheBuildRefusal(t *testing.T) {
	withSystemUpdateBuild(t, "v0.1.0-alpha.13", strings.Repeat("c", 40))
	server := rpc.NewServer()
	if err := server.RegisterName("Agent", &Agent{}); err != nil {
		t.Fatal(err)
	}
	serverConn, clientConn := net.Pipe()
	go server.ServeConn(serverConn)
	client := rpc.NewClient(clientConn)
	defer client.Close()
	request := &transport.SiteTasksMoveRequest{ExpectedBuildCommit: strings.Repeat("a", 40), RequestID: "build-refusal-0123456789abcdef"}
	for _, method := range []string{"Agent.MoveSiteTasksV1", "Agent.UndoSiteTasksMoveV1"} {
		var resp transport.SiteTasksMoveResponse
		if err := client.Call(method, request, &resp); err != nil {
			t.Fatal(err)
		}
		if resp.Refusal != "build" || resp.Outcome != transport.SiteTasksRefused {
			t.Fatalf("%s: %+v", method, resp)
		}
	}
	var rebuild transport.SiteTaskSourceResponse
	if err := client.Call("Agent.RebuildSiteTaskSourceV1", request, &rebuild); err != nil {
		t.Fatal(err)
	}
	if rebuild.Refusal != "build" || rebuild.Outcome != transport.SiteTasksRefused || rebuild.Error == "" {
		t.Fatalf("the rebuild: %+v", rebuild)
	}
}
