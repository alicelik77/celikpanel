package main

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/licensing"
)

func TestCheckFollowsThePinnedKey(t *testing.T) {
	var out, errOut bytes.Buffer
	code := check(&out, &errOut)
	_, err := licensing.OperatorKey()
	if err != nil {
		if code != 1 || out.Len() != 0 || !strings.Contains(errOut.String(), "refused: this release would carry no usable operator licence key") ||
			!strings.Contains(errOut.String(), "Next: ") {
			t.Fatalf("unusable pin: %d %q %q", code, out.String(), errOut.String())
		}
		if licensing.OperatorPublicKeyHex != "" {
			t.Fatalf("a non-empty pin is not usable: %v", err)
		}
		return
	}
	if code != 0 || !strings.Contains(out.String(), licensing.OperatorPublicKeyHex) {
		t.Fatalf("usable pin: %d %q %q", code, out.String(), errOut.String())
	}
}

// make dist runs the pin check first, before the database tool is placed and
// anything is built.
func TestDistChecksThePinFirst(t *testing.T) {
	makefile, err := os.ReadFile("../../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	recipe := regexp.MustCompile(`(?m)^dist:[^\n]*\n((?:\t[^\n]*\n|\s*\n)+)`).FindSubmatch(makefile)
	if recipe == nil {
		t.Fatal("no dist recipe")
	}
	var steps []string
	for _, line := range strings.Split(string(recipe[1]), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "@printf") {
			steps = append(steps, line)
		}
	}
	if len(steps) == 0 || steps[0] != "$(MAKE) operator-pin-check" {
		t.Fatalf("dist steps: %q", steps)
	}
	if !regexp.MustCompile(`(?m)^operator-pin-check: check-go[^\n]*\n\t[^\n]*\$\(GO\)" run \./deploy/operator-pin-check\n`).Match(makefile) {
		t.Fatal("operator-pin-check does not run deploy/operator-pin-check")
	}
}
