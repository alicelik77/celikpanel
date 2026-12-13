package serviceapps

import (
	"strings"
	"testing"
)

// systemd reads EnvironmentFile= as root and follows links: the unit must
// name root's file, never one inside the site's folder (alpha.118 fix).
func TestUnitEnvironmentFileIsOutsideTheSite(t *testing.T) {
	text, err := RenderUnit(n8nParams(t))
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, line := range strings.Split(text, "\n") {
		if value, ok := strings.CutPrefix(line, "EnvironmentFile="); ok {
			found++
			if value != EnvDir+"/celiksvc-12.env" || EnvDir != "/etc/celikpanel-svcapps" {
				t.Fatalf("EnvironmentFile=%s", value)
			}
		}
	}
	if found != 1 {
		t.Fatalf("EnvironmentFile= lines: %d", found)
	}
	p := n8nParams(t)
	env, err := RenderEnv(EnvParams{App: p.App, Domain: "flows.example.com", Layout: p.Layout, Port: 21010, AuxPort: 21011,
		Generated: map[string]string{"N8N_ENCRYPTION_KEY": strings.Repeat("ab", 32)}})
	if err != nil || UnitTextState(env) != "ours" {
		t.Fatalf("environment file header: %v", err)
	}
	if UnitTextState(env+"OWNER=\"x\"\n") != "edited" {
		t.Fatal("an owner's edit of the environment file must be detected")
	}
}

func TestRenderLegacyEnvKeepsOnlyValidLines(t *testing.T) {
	text, err := RenderLegacyEnv(n8nParams(t).App, map[string]string{"N8N_PORT": "21010", "bad key": "x", "OK_EMPTY": ""})
	if err != nil || UnitTextState(text) != "ours" {
		t.Fatal(err)
	}
	env := ParseEnv(text)
	if env["N8N_PORT"] != "21010" || len(env) != 2 {
		t.Fatalf("env: %v", env)
	}
}
