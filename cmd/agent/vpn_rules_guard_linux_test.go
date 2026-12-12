package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The VPN rules guard's script (alpha.165), run by /bin/sh as the timer runs
// it, against stand-ins for nft, wg, systemctl and sleep that keep the
// table, its chains and the masquerade rule as files. The configuration,
// the state file and PATH are the test's; every other byte is the script
// CelikPanel installs.

type guardRun struct {
	t      *testing.T
	bin    string
	fake   string
	conf   string
	state  string
	script string
	config []byte
	// env is the script's environment (the timer's: PATH and LC_ALL=C
	// unless a test sets another), exit its last exit status.
	env  []string
	exit int
}

const guardFakeNFT = `#!/bin/sh
PATH=/usr/bin:/bin
F=@FAKE@
if [ "$1" = list ]; then
	if [ -e "$F/unreadable" ]; then echo "Error: Operation not permitted" >&2; exit 1; fi
	if [ ! -e "$F/table" ]; then
		# nft's message comes from the C library, in the locale's language.
		if [ "${LC_ALL:-}" = C ]; then
			echo "Error: No such file or directory; did you mean table 'filter' in family inet?" >&2
		else
			echo "Hata: Böyle bir dosya ya da dizin yok" >&2
		fi
		exit 1
	fi
	echo "table inet celikpanel_vpn {"
	echo '	comment "celikpanel-vpn-managed"'
	for chain in forward output input; do
		if [ -e "$F/chain.$chain" ]; then
			printf '\tchain %s {\n\t\ttype filter hook %s priority filter; policy accept;\n\t}\n' "$chain" "$chain"
		fi
	done
	if [ -e "$F/chain.postrouting" ]; then
		printf '\tchain postrouting {\n\t\ttype nat hook postrouting priority srcnat; policy accept;\n'
		if [ -e "$F/masquerade.rules" ]; then sed 's/^/\t\t/' "$F/masquerade.rules"; fi
		printf '\t}\n'
	fi
	echo "}"
	exit 0
fi
printf '%s\n' "$*" >> "$F/nft.log"
# The masquerade line's commands must never run while the limit's three
# chains are not all loaded at that moment (closed before open).
limit_whole() { [ -e "$F/chain.forward" ] && [ -e "$F/chain.output" ] && [ -e "$F/chain.input" ]; }
case "$1" in
"add table inet celikpanel_vpn { comment"*)
	if [ -e "$F/refuse" ]; then cat "$F/refuse" >&2; exit 1; fi
	touch "$F/table" "$F/chain.forward" "$F/chain.output" "$F/chain.input"
	exit 0 ;;
esac
case "$1 $2" in
"add table") limit_whole || printf '%s\n' "$*" >> "$F/violation"; touch "$F/table"; exit 0 ;;
"add chain")
	[ "$5" != postrouting ] || limit_whole || printf '%s\n' "$*" >> "$F/violation"
	[ -e "$F/table" ] || { echo "Error: No such file or directory" >&2; exit 1; }
	touch "$F/chain.$5"; exit 0 ;;
"add rule")
	[ "$5" != postrouting ] || limit_whole || printf '%s\n' "$*" >> "$F/violation"
	[ -e "$F/chain.$5" ] || { echo "Error: No such file or directory" >&2; exit 1; }
	if [ -e "$F/refuse-masquerade" ]; then echo "Error: Could not process rule" >&2; exit 1; fi
	if [ "$*" = "add rule inet celikpanel_vpn postrouting ip saddr 10.8.0.0/24 oifname eth0 masquerade comment celikpanel-vpn-managed" ]; then
		echo 'ip saddr 10.8.0.0/24 oifname "eth0" masquerade comment "celikpanel-vpn-managed"' >> "$F/masquerade.rules"
	else
		printf '%s\n' "$*" >> "$F/masquerade.rules"
	fi
	exit 0 ;;
esac
exit 1
`

const guardFakeWG = `#!/bin/sh
F=@FAKE@
[ "$1 $2" = "show interfaces" ] || exit 1
if [ -e "$F/up" ]; then echo "wg9 wg0"; fi
exit 0
`

const guardFakeSystemctl = `#!/bin/sh
PATH=/usr/bin:/bin
F=@FAKE@
printf '%s\n' "$*" >> "$F/systemctl.log"
if [ -e "$F/active" ]; then cat "$F/active"; else echo active; fi
exit 0
`

const guardFakeSleep = `#!/bin/sh
PATH=/usr/bin:/bin
F=@FAKE@
printf '%s\n' "$*" >> "$F/sleep.log"
if [ -e "$F/sleep-restores" ]; then
	touch "$F/table" "$F/chain.forward" "$F/chain.output" "$F/chain.input" "$F/chain.postrouting"
	echo 'ip saddr 10.8.0.0/24 oifname "eth0" masquerade comment "celikpanel-vpn-managed"' > "$F/masquerade.rules"
fi
if [ -e "$F/sleep-down" ]; then rm -f "$F/up"; fi
exit 0
`

// newGuardRun prepares the guard for eth0 with config as
// /etc/wireguard/wg0.conf, the interface up and the table gone.
func newGuardRun(t *testing.T, config string, withNFT bool) *guardRun {
	t.Helper()
	dir := t.TempDir()
	g := &guardRun{t: t, fake: filepath.Join(dir, "fake"), conf: filepath.Join(dir, "wg0.conf"), state: filepath.Join(dir, "guard.state"),
		config: []byte(config), env: []string{"PATH=/usr/bin:/bin", "LC_ALL=C"}}
	bin := filepath.Join(dir, "bin")
	g.bin = bin
	for _, folder := range []string{g.fake, bin} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	fakes := map[string]string{"wg": guardFakeWG, "systemctl": guardFakeSystemctl, "sleep": guardFakeSleep}
	if withNFT {
		fakes["nft"] = guardFakeNFT
	}
	for name, text := range fakes {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(strings.ReplaceAll(text, "@FAKE@", g.fake)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// The real tools the script uses besides the stand-ins; nothing else is
	// on its PATH.
	for _, tool := range []string{"awk", "grep", "cat"} {
		path, err := exec.LookPath(tool)
		if err != nil {
			t.Skipf("%s is not installed here", tool)
		}
		if err := os.Symlink(path, filepath.Join(bin, tool)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(g.conf, g.config, 0o600); err != nil {
		t.Fatal(err)
	}
	script := renderVPNGuardScript("eth0")
	for old, replacement := range map[string]string{
		"\nPATH=/usr/sbin:/usr/bin:/sbin:/bin\n":    "\nPATH=" + bin + "\n",
		"\nconf=/etc/wireguard/wg0.conf\n":          "\nconf=" + g.conf + "\n",
		"\nstate=/run/celikpanel-vpn-guard.state\n": "\nstate=" + g.state + "\n",
	} {
		if strings.Count(script, old) != 1 {
			t.Fatalf("the script does not hold %q once", old)
		}
		script = strings.Replace(script, old, replacement, 1)
	}
	g.script = filepath.Join(dir, "celikpanel-vpn-guard")
	if err := os.WriteFile(g.script, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	g.set("up", true)
	return g
}

func (g *guardRun) set(name string, on bool) {
	g.t.Helper()
	path := filepath.Join(g.fake, name)
	if !on {
		os.Remove(path)
		return
	}
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		g.t.Fatal(err)
	}
}

func (g *guardRun) setText(name, text string) {
	g.t.Helper()
	if err := os.WriteFile(filepath.Join(g.fake, name), []byte(text), 0o644); err != nil {
		g.t.Fatal(err)
	}
}

const guardMasqueradeListed = `ip saddr 10.8.0.0/24 oifname "eth0" masquerade comment "celikpanel-vpn-managed"`

// chains loads the table with the named chains; a postrouting chain holds
// CelikPanel's masquerade rule.
func (g *guardRun) chains(names ...string) {
	g.t.Helper()
	g.set("table", true)
	for _, name := range names {
		g.set("chain."+name, true)
		if name == "postrouting" {
			g.setText("masquerade.rules", guardMasqueradeListed+"\n")
		}
	}
}

// run runs the script once and answers what it wrote for the journal; the
// exit status is kept in g.exit.
func (g *guardRun) run() string {
	g.t.Helper()
	command := exec.Command("/bin/sh", g.script)
	command.Env = g.env
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	g.exit = 0
	if err := command.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			g.t.Fatalf("the guard did not run: %v", err)
		}
		g.exit = exit.ExitCode()
	}
	if stderr.Len() != 0 {
		g.t.Fatalf("the guard wrote to stderr: %s", stderr.String())
	}
	if violation := g.lines("violation"); len(violation) != 0 {
		g.t.Fatalf("the masquerade line ran while the limit's three chains were not all loaded: %v", violation)
	}
	if current, err := os.ReadFile(g.conf); err == nil && !bytes.Equal(current, g.config) {
		g.t.Fatal("the guard changed the configuration")
	}
	return stdout.String()
}

// finding is the first line of the guard's state file (what the Agent reads).
func (g *guardRun) finding() string {
	data, _ := os.ReadFile(g.state)
	key, _, _ := strings.Cut(string(data), "\n")
	return key
}

func (g *guardRun) lines(name string) []string {
	data, _ := os.ReadFile(filepath.Join(g.fake, name))
	text := strings.TrimSuffix(string(data), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

func (g *guardRun) present() []string {
	var out []string
	for _, chain := range []string{"forward", "output", "input", "postrouting"} {
		if _, err := os.Stat(filepath.Join(g.fake, "chain."+chain)); err == nil {
			out = append(out, chain)
		}
	}
	return out
}

func guardFilterScript() string {
	return strings.TrimSuffix(strings.TrimPrefix(vpnForwardFilterPreUp("eth0"), "PreUp = nft '"), "'")
}

// The masquerade line's three commands as nft receives them (the shell takes
// the double quotes of the third away, as it does when wg-quick runs it).
var guardMasqueradeCalls = []string{
	`add table inet celikpanel_vpn { comment "celikpanel-vpn-managed"; }`,
	`add chain inet celikpanel_vpn postrouting { type nat hook postrouting priority 100 ; }`,
	`add rule inet celikpanel_vpn postrouting ip saddr 10.8.0.0/24 oifname eth0 masquerade comment celikpanel-vpn-managed`,
}

func guardConfig(peers bool) string {
	config := string(renderVPNServerConfig(testVPNKey, "eth0"))
	if peers {
		config += "\n[Peer]\nPublicKey = " + testVPNKey + "\nAllowedIPs = 10.8.0.2/32\n"
	}
	return config
}

// TestVPNGuardPutsTheTableBackFromTheConfigurationsLines: the table gone
// with the interface up, the guard runs the filter line's transaction, then
// the masquerade line's three commands, exactly as the configuration holds
// them, says so once in the journal, ends with success, and the next run
// does nothing (one masquerade rule, not two).
func TestVPNGuardPutsTheTableBackFromTheConfigurationsLines(t *testing.T) {
	g := newGuardRun(t, guardConfig(true), true)
	out := g.run()
	if !strings.Contains(out, "celikpanel-vpn-guard: the VPN's rules were cleared") || strings.Count(out, "\n") != 1 || g.exit != 0 || g.finding() != "reloaded" {
		t.Fatalf("journal = %q, exit %d, finding %q", out, g.exit, g.finding())
	}
	if strings.Contains(out, "not CelikPanel's") {
		t.Fatalf("CelikPanel's own configuration is said to hold other lines: %q", out)
	}
	calls := g.lines("nft.log")
	want := append([]string{guardFilterScript()}, guardMasqueradeCalls...)
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("nft ran:\n%s", strings.Join(calls, "\n"))
	}
	if calls[0] != renderVPNFilterScript("eth0", false, 1) {
		t.Fatal("the filter transaction is not version 1's for eth0")
	}
	if !reflect.DeepEqual(g.present(), []string{"forward", "output", "input", "postrouting"}) || len(g.lines("masquerade.rules")) != 1 {
		t.Fatalf("after the run: chains %v, masquerade rules %d", g.present(), len(g.lines("masquerade.rules")))
	}
	if len(g.lines("sleep.log")) != 1 || g.lines("sleep.log")[0] != vpnGuardSettleSeconds {
		t.Fatalf("the settle pause = %v", g.lines("sleep.log"))
	}
	for _, call := range g.lines("systemctl.log") {
		if call != "is-active wg-quick@wg0" {
			t.Fatalf("systemctl %s", call)
		}
	}
	if again := g.run(); again != "" || len(g.lines("nft.log")) != 4 || len(g.lines("masquerade.rules")) != 1 || g.exit != 0 || g.finding() != "loaded" {
		t.Fatalf("the second run: journal %q, nft calls %d, masquerade rules %d, exit %d", again, len(g.lines("nft.log")), len(g.lines("masquerade.rules")), g.exit)
	}
}

// TestVPNGuardPutsBackOnlyWhatAClearingTook: the guard is there for a
// clearing of everything. Each of the limit's chains deleted alone, and the
// masquerade chain deleted alone while the limit is whole, are someone's
// selective change: nothing is run, the journal names it once, the finding
// is "left" and the run ends with success. The table there with none of the
// limit's chains is a clearing: the limit comes back (and only it, the
// masquerade rule being loaded).
func TestVPNGuardPutsBackOnlyWhatAClearingTook(t *testing.T) {
	for _, gone := range []string{"forward", "output", "input"} {
		g := newGuardRun(t, guardConfig(false), true)
		var kept []string
		for _, chain := range []string{"forward", "output", "input", "postrouting"} {
			if chain != gone {
				kept = append(kept, chain)
			}
		}
		g.chains(kept...)
		out := g.run()
		if calls := g.lines("nft.log"); len(calls) != 0 || g.exit != 0 || g.finding() != "left:p" ||
			!strings.Contains(out, "only part of the chains that limit the VPN's devices is loaded") || strings.Count(out, "\n") != 1 {
			t.Fatalf("%s deleted alone: nft ran %v, exit %d, finding %q, journal %q", gone, calls, g.exit, g.finding(), out)
		}
		if again := g.run(); again != "" || g.exit != 0 || len(g.lines("nft.log")) != 0 {
			t.Fatalf("%s deleted alone, second run: %q", gone, again)
		}
	}
	g := newGuardRun(t, guardConfig(false), true)
	g.chains("forward", "output", "input")
	out := g.run()
	if calls := g.lines("nft.log"); len(calls) != 0 || g.exit != 0 || g.finding() != "left:r" ||
		!strings.Contains(out, "the masquerade chain is not loaded or holds no CelikPanel rule while the VPN's rules were not cleared as a whole") {
		t.Fatalf("postrouting deleted alone: nft ran %v, exit %d, finding %q, journal %q", calls, g.exit, g.finding(), out)
	}
	// An empty postrouting chain (its rule deleted) never reads as loaded.
	g = newGuardRun(t, guardConfig(false), true)
	g.chains("forward", "output", "input")
	g.set("chain.postrouting", true)
	if out := g.run(); len(g.lines("nft.log")) != 0 || g.finding() != "left:r" || out == "" {
		t.Fatalf("an empty postrouting chain: nft %v, finding %q", g.lines("nft.log"), g.finding())
	}
	g = newGuardRun(t, guardConfig(false), true)
	g.chains("postrouting")
	if out := g.run(); !reflect.DeepEqual(g.lines("nft.log"), []string{guardFilterScript()}) || g.exit != 0 || g.finding() != "reloaded" ||
		len(g.lines("masquerade.rules")) != 1 {
		t.Fatalf("none of the limit's chains: nft %v, exit %d, journal %q", g.lines("nft.log"), g.exit, out)
	}
	g = newGuardRun(t, guardConfig(false), true)
	g.chains("forward", "output", "input", "postrouting")
	if out := g.run(); out != "" || len(g.lines("nft.log")) != 0 || len(g.lines("sleep.log")) != 0 || g.exit != 0 || g.finding() != "loaded" {
		t.Fatalf("all loaded: journal %q, nft %v", out, g.lines("nft.log"))
	}
}

// TestVPNGuardCompletesTheMasqueradeItOwes: nft takes the limit but refuses
// the masquerade rule (an empty postrouting chain is left): the run ends
// with failure, the finding says so, and the masquerade line is still owed;
// the next run completes it. A run cut after the limit was put back (the
// masquerade owed in the state file) is completed the same way; without
// that debt the same table is left as it is.
func TestVPNGuardCompletesTheMasqueradeItOwes(t *testing.T) {
	g := newGuardRun(t, guardConfig(false), true)
	g.set("refuse-masquerade", true)
	out := g.run()
	if g.exit == 0 || g.finding() != "failed:masquerade" || !strings.Contains(out, "nft did not take CelikPanel's PostUp masquerade line") ||
		!reflect.DeepEqual(g.present(), []string{"forward", "output", "input", "postrouting"}) || len(g.lines("masquerade.rules")) != 0 {
		t.Fatalf("refused: exit %d, finding %q, journal %q, chains %v", g.exit, g.finding(), out, g.present())
	}
	if again := g.run(); again != "" || g.exit == 0 {
		t.Fatalf("refused again: journal %q, exit %d", again, g.exit)
	}
	g.set("refuse-masquerade", false)
	out = g.run()
	if g.exit != 0 || g.finding() != "reloaded" || len(g.lines("masquerade.rules")) != 1 || !strings.Contains(out, "put them back") {
		t.Fatalf("completed: exit %d, finding %q, journal %q, rules %v", g.exit, g.finding(), out, g.lines("masquerade.rules"))
	}
	if again := g.run(); again != "" || g.exit != 0 || g.finding() != "loaded" {
		t.Fatalf("after: %q", again)
	}
	// A run cut after the limit came back: the debt is in the state file.
	g = newGuardRun(t, guardConfig(false), true)
	g.chains("forward", "output", "input")
	if err := os.WriteFile(g.state, []byte("loaded\nyes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := g.run(); g.exit != 0 || !reflect.DeepEqual(g.lines("nft.log"), guardMasqueradeCalls) || g.finding() != "reloaded" {
		t.Fatalf("owed: exit %d, nft %v, journal %q", g.exit, g.lines("nft.log"), out)
	}
	if data, _ := os.ReadFile(g.state); string(data) != "reloaded\n\n" {
		t.Fatalf("the debt was not cleared: %q", data)
	}
	// Owed, but the limit is not whole: closed before open.
	g = newGuardRun(t, guardConfig(false), true)
	g.chains("forward", "output")
	os.WriteFile(g.state, []byte("loaded\nyes\n"), 0o644)
	if g.run(); len(g.lines("nft.log")) != 0 || g.finding() != "left:pr" {
		t.Fatalf("owed beside a partial limit: nft %v, finding %q", g.lines("nft.log"), g.finding())
	}
}

// TestVPNGuardRunsNoLineTheConfigurationDoesNotHoldExactly: look-alikes,
// injected shell, another interface, a Windows line end, a line under a
// peer, a commented line and an owner's own WireGuard: nothing is run,
// nothing of the file is executed, the file is unchanged, the journal names
// what was left once (and the interface the guard's copy was written for,
// and that the devices are not let out to the internet without the limit),
// and the run ends with success.
func TestVPNGuardRunsNoLineTheConfigurationDoesNotHoldExactly(t *testing.T) {
	dir := t.TempDir()
	pwned := filepath.Join(dir, "pwned")
	header := "[Interface]\n" + vpnConfigHeader + "\nAddress = 10.8.0.1/24\nListenPort = 51820\nPrivateKey = " + testVPNKey + "\n"
	filter, masquerade := vpnForwardFilterPreUp("eth0"), vpnConfigPostUpLine("eth0")
	for name, config := range map[string]string{
		"another interface":        header + vpnConfigPostUpLine("ens3") + "\n" + vpnForwardFilterPreUp("ens3") + "\n" + vpnConfigPostDown + "\n",
		"injected after the lines": header + masquerade + "; /usr/bin/touch " + pwned + "\n" + filter + " $(/usr/bin/touch " + pwned + ")\n",
		"injected inside the lines": header + strings.Replace(masquerade, "masquerade comment", "masquerade comment $(/usr/bin/touch "+pwned+")", 1) + "\n" +
			strings.Replace(filter, "add table", "add table `/usr/bin/touch "+pwned+"`", 1) + "\n",
		"a changed filter line":  header + masquerade + "\n" + strings.Replace(filter, "tcp dport 25", "tcp dport 26", 1) + "\n",
		"Windows line ends":      strings.ReplaceAll(header+masquerade+"\n"+filter+"\n", "\n", "\r\n"),
		"under a peer":           header + "\n[Peer]\nPublicKey = " + testVPNKey + "\n" + masquerade + "\n" + filter + "\n",
		"under an indented peer": header + "  [Peer] # the phone\n" + masquerade + "\n" + filter + "\n",
		"commented":              header + "# " + masquerade + "\n#" + filter + "\n",
		"indented":               header + " " + masquerade + "\n\t" + filter + "\n",
		"the owner's own":        "[Interface]\nAddress = 10.9.0.1/24\nPostUp = /usr/bin/touch " + pwned + "\nPreUp = nft add table inet owner\n",
		"a section named alike":  "[ Interface]\n" + masquerade + "\n" + filter + "\n[Interfaces]\n" + masquerade + "\n",
	} {
		g := newGuardRun(t, config, true)
		out := g.run()
		if calls := g.lines("nft.log"); len(calls) != 0 {
			t.Fatalf("%s: nft ran %v", name, calls)
		}
		if _, err := os.Lstat(pwned); err == nil {
			t.Fatalf("%s: a command from the file ran", name)
		}
		if !strings.Contains(out, "does not hold the PreUp line this guard carries for eth0 exactly") || strings.Count(out, "\n") != 1 ||
			!strings.Contains(out, "the VPN's devices are not let out to the internet without the limit (restarting the VPN runs the file as it is)") ||
			g.exit != 0 || g.finding() != "left:fn" {
			t.Fatalf("%s: journal %q, exit %d, finding %q", name, out, g.exit, g.finding())
		}
		if again := g.run(); again != "" {
			t.Fatalf("%s: the same finding is written again: %q", name, again)
		}
	}
}

// TestVPNGuardEarlierFormIsNotLetOutWithoutTheLimit: a configuration without
// the limit's line exactly (an earlier release's, with the masquerade line
// only; the limit's line commented out, removed or changed by its owner,
// with or without other PreUp or PostUp lines) gets nothing put back after
// any clearing: the masquerade line is not run without the limit, the
// journal says so once, and the run ends with success. Restarting the VPN
// runs the file as it is.
func TestVPNGuardEarlierFormIsNotLetOutWithoutTheLimit(t *testing.T) {
	dir := t.TempDir()
	ran := filepath.Join(dir, "ran")
	filter := vpnForwardFilterPreUp("eth0")
	for name, config := range map[string]string{
		"an earlier release's file":             earlierVPNConfig(true),
		"the limit's line commented out":        strings.Replace(guardConfig(true), filter, "#"+filter, 1),
		"the limit's line removed, PostUp true": strings.Replace(guardConfig(true), filter, "PostUp = true", 1),
		"beside a line of the owner's":          strings.Replace(earlierVPNConfig(true), vpnConfigPostDown, "PreUp = /usr/bin/touch "+ran+"\n"+vpnConfigPostDown, 1),
		"beside two lines of the owner's": strings.Replace(earlierVPNConfig(true), vpnConfigPostDown,
			"PreUp = /usr/bin/touch "+ran+"\nPostUp = /usr/bin/touch "+ran+"\n"+vpnConfigPostDown, 1),
	} {
		for _, table := range []string{"gone", "there, no chain", "there, owed"} {
			g := newGuardRun(t, config, true)
			switch table {
			case "there, no chain":
				g.set("table", true)
			case "there, owed":
				g.set("table", true)
				os.WriteFile(g.state, []byte("reloaded\nyes\n"), 0o644)
			}
			out := g.run()
			if calls := g.lines("nft.log"); len(calls) != 0 || g.exit != 0 || g.finding() != "left:fn" || strings.Count(out, "\n") != 1 ||
				!strings.Contains(out, "the masquerade chain is not loaded and was not put back either: the VPN's devices are not let out to the internet without the limit (restarting the VPN runs the file as it is)") {
				t.Fatalf("%s, table %s: nft %v, exit %d, finding %q, journal %q", name, table, calls, g.exit, g.finding(), out)
			}
			if again := g.run(); again != "" || len(g.lines("nft.log")) != 0 {
				t.Fatalf("%s, table %s, again: %q", name, table, again)
			}
		}
	}
	if _, err := os.Lstat(ran); err == nil {
		t.Fatal("the owner's line ran")
	}
}

// TestVPNGuardPutsTheTableBackForReal: in a private network namespace with
// the real nft, the new setup's lines as wg-quick runs them, then "nft flush
// ruleset": the guard puts back exactly the table the lines made (the
// committed listing of nftables v1.1.3), the next run changes nothing (one
// masquerade rule); a masquerade chain deleted alone is left as it is and
// named once; a later clearing of everything is put back whole. The
// interface and wg-quick's state are the stand-ins'.
func TestVPNGuardPutsTheTableBackForReal(t *testing.T) {
	g := newGuardRun(t, guardConfig(true), false)
	if err := os.Symlink("/usr/sbin/nft", filepath.Join(g.bin, "nft")); err != nil {
		t.Fatal(err)
	}
	masquerade := strings.TrimPrefix(earlierMasqueradeLineEth0, "PostUp = ")
	filter := strings.TrimPrefix(vpnForwardFilterPreUp("eth0"), "PreUp = ")
	guard := "sh " + shellQuote(g.script)
	output := namespaceShell(t, []string{"-rn"}, `
bash -c `+shellQuote(filter)+`
bash -c `+shellQuote(masquerade)+`
nft flush ruleset
nft list tables
echo ===
`+guard+`
nft list table inet celikpanel_vpn
echo ===
`+guard+`
nft list table inet celikpanel_vpn
echo ===
nft delete chain inet celikpanel_vpn postrouting
`+guard+`
nft list table inet celikpanel_vpn
echo ===
nft flush ruleset
`+guard+`
nft list table inet celikpanel_vpn
`)
	parts := strings.Split(output, "===\n")
	if len(parts) != 5 || strings.TrimSpace(parts[0]) != "" {
		t.Fatalf("unexpected output:\n%s", output)
	}
	fixture := readVPNFilterFixture(t)
	version, _ := exec.Command("/usr/sbin/nft", "--version").Output()
	for index, part := range parts[1:] {
		var journal, listing []string
		for _, line := range strings.SplitAfter(part, "\n") {
			if strings.HasPrefix(line, "celikpanel-vpn-guard: ") {
				journal = append(journal, line)
			} else if line != "" {
				listing = append(listing, line)
			}
		}
		table := strings.Join(listing, "")
		if index == 2 {
			// The masquerade chain deleted alone: left, named once.
			if _, filter := classifyVPNTable(table, "eth0"); filter != vpnTableFilterOurs || strings.Contains(table, "postrouting") ||
				len(journal) != 1 || !strings.Contains(journal[0], "was left as it is") {
				t.Fatalf("run 3: journal %q, table:\n%s", journal, table)
			}
			continue
		}
		if earlier, filter := classifyVPNTable(table, "eth0"); !earlier || filter != vpnTableFilterOurs {
			t.Fatalf("run %d: the table is not read as the filter and the masquerade (%v/%d):\n%s", index+1, earlier, filter, table)
		}
		if strings.Count(table, " masquerade ") != 1 {
			t.Fatalf("run %d: masquerade rules:\n%s", index+1, table)
		}
		if strings.Contains(string(version), "v1.1.3") && table != fixture {
			t.Fatalf("run %d: the table differs from the fixture printed by the same nft:\n%s", index+1, table)
		}
		if wantJournal := index != 1; (len(journal) == 1) != wantJournal || (wantJournal && !strings.Contains(journal[0], "put them back")) {
			t.Fatalf("run %d: journal %q", index+1, journal)
		}
	}
	t.Logf("checked with %s", strings.TrimSpace(string(version)))
}

// TestVPNGuardReadsTheSectionAsWgQuickDoes: a section name with spaces or a
// comment around it is the section wg-quick reads.
func TestVPNGuardReadsTheSectionAsWgQuickDoes(t *testing.T) {
	config := strings.Replace(guardConfig(true), "[Interface]\n", "  [Interface]   # the server\n", 1)
	g := newGuardRun(t, config, true)
	g.run()
	if calls := g.lines("nft.log"); len(calls) != 4 {
		t.Fatalf("nft ran %v", calls)
	}
}

// TestVPNGuardDoesNothingWhenTheVPNIsNotUp: the interface down (the VPN
// stopped or removed), wg-quick starting or stopping it, or no
// configuration: nothing is run and the run ends with success. No nft, nft
// unable to read the rules, or a configuration that cannot be read: nothing
// is run, and the run ends with failure (it could not read what it must).
func TestVPNGuardDoesNothingWhenTheVPNIsNotUp(t *testing.T) {
	g := newGuardRun(t, guardConfig(true), true)
	g.set("up", false)
	if out := g.run(); out != "" || len(g.lines("nft.log")) != 0 || g.exit != 0 || g.finding() != "down" {
		t.Fatalf("down: %q %v %d", out, g.lines("nft.log"), g.exit)
	}
	for _, state := range []string{"activating", "deactivating", "reloading"} {
		g = newGuardRun(t, guardConfig(true), true)
		g.setText("active", state+"\n")
		if out := g.run(); out != "" || len(g.lines("nft.log")) != 0 || g.exit != 0 {
			t.Fatalf("%s: %q %v", state, out, g.lines("nft.log"))
		}
	}
	g = newGuardRun(t, guardConfig(true), true)
	os.Remove(g.conf)
	g.config = nil
	if out := g.run(); out != "" || len(g.lines("nft.log")) != 0 || g.exit != 0 || g.finding() != "noconfig" {
		t.Fatalf("no configuration: %q", out)
	}
	g = newGuardRun(t, guardConfig(true), false)
	if out := g.run(); !strings.Contains(out, "nft is not installed") || g.exit == 0 || g.finding() != "no_nft" {
		t.Fatalf("no nft: %q %d", out, g.exit)
	}
	g = newGuardRun(t, guardConfig(true), true)
	g.set("unreadable", true)
	if out := g.run(); !strings.Contains(out, "nft could not read the VPN's rules (nft: Error: Operation not permitted)") || len(g.lines("nft.log")) != 0 ||
		g.exit == 0 || g.finding() != "unreadable:nft" {
		t.Fatalf("unreadable: %q %v %d", out, g.lines("nft.log"), g.exit)
	}
	if os.Geteuid() != 0 {
		g = newGuardRun(t, guardConfig(true), true)
		os.Chmod(g.conf, 0)
		if out := g.run(); !strings.Contains(out, "cannot be read") || len(g.lines("nft.log")) != 0 || g.exit == 0 || g.finding() != "unreadable:file" {
			t.Fatalf("an unreadable file: %q", out)
		}
	}
	// The VPN stopped during the settle pause.
	g = newGuardRun(t, guardConfig(true), true)
	g.set("sleep-down", true)
	if out := g.run(); out != "" || len(g.lines("nft.log")) != 0 || g.exit != 0 {
		t.Fatalf("stopped during the pause: %q %v", out, g.lines("nft.log"))
	}
}

// TestVPNGuardReadsNftInTheCLocale: the timer's environment may carry a
// language of the server's (systemd passes the system locale); nft's "no
// such table" comes from the C library in that language. The script reads
// it in the C locale, so a gone table is still known as gone.
func TestVPNGuardReadsNftInTheCLocale(t *testing.T) {
	g := newGuardRun(t, guardConfig(true), true)
	g.env = []string{"PATH=/usr/bin:/bin", "LANG=tr_TR.UTF-8", "LC_MESSAGES=tr_TR.UTF-8"}
	out := g.run()
	if g.exit != 0 || g.finding() != "reloaded" || len(g.lines("nft.log")) != 4 {
		t.Fatalf("with a Turkish locale: exit %d, finding %q, journal %q", g.exit, g.finding(), out)
	}
}

// TestVPNGuardLeavesAGapThatClosesByItself: wg-quick between its PreUp and
// PostUp lines (outside systemd) fills the gap during the pause; nothing is
// run.
func TestVPNGuardLeavesAGapThatClosesByItself(t *testing.T) {
	g := newGuardRun(t, guardConfig(true), true)
	g.set("sleep-restores", true)
	if out := g.run(); out != "" || len(g.lines("nft.log")) != 0 || g.exit != 0 {
		t.Fatalf("journal %q, nft %v", out, g.lines("nft.log"))
	}
}

// TestVPNGuardOpensNothingWithoutTheFilter: nft refuses the filter line;
// the masquerade line is not run (closed before open), the journal says so
// once (nft's words as they are), every run ends with failure while it
// lasts, and the next run tries again.
func TestVPNGuardOpensNothingWithoutTheFilter(t *testing.T) {
	g := newGuardRun(t, guardConfig(true), true)
	g.setText("refuse", `Error: Could not process rule \c here`+"\n")
	out := g.run()
	if calls := g.lines("nft.log"); !reflect.DeepEqual(calls, []string{guardFilterScript()}) {
		t.Fatalf("nft ran %v", calls)
	}
	if len(g.present()) != 0 || g.exit == 0 || g.finding() != "failed:filter" ||
		!strings.Contains(out, `(nft: Error: Could not process rule \c here), so the VPN's devices are not limited and the masquerade line was not run`) {
		t.Fatalf("chains %v, exit %d, journal %q", g.present(), g.exit, out)
	}
	if again := g.run(); again != "" || len(g.lines("nft.log")) != 2 || g.exit == 0 {
		t.Fatalf("the second run: journal %q, nft calls %d, exit %d", again, len(g.lines("nft.log")), g.exit)
	}
	g.set("refuse", false)
	if out := g.run(); !strings.Contains(out, "put them back") || len(g.present()) != 4 || g.exit != 0 {
		t.Fatalf("once nft takes it: %q %v", out, g.present())
	}
}

// TestVPNGuardJournalsAChangedReasonOnce: one journal line per change of
// finding and of its reason's class: a second reason under the same finding
// ("left") is written once, then nothing while it stays.
func TestVPNGuardJournalsAChangedReasonOnce(t *testing.T) {
	g := newGuardRun(t, guardConfig(false), true)
	g.chains("forward", "output", "postrouting")
	if out := g.run(); strings.Count(out, "\n") != 1 || g.finding() != "left:p" {
		t.Fatalf("first: %q %q", out, g.finding())
	}
	os.Remove(filepath.Join(g.fake, "chain.postrouting"))
	if out := g.run(); strings.Count(out, "\n") != 1 || g.finding() != "left:pr" || !strings.Contains(out, "the masquerade chain is not loaded") {
		t.Fatalf("a second reason: %q %q", out, g.finding())
	}
	if out := g.run(); out != "" {
		t.Fatalf("the same again: %q", out)
	}
}

// TestVPNGuardNamesTheOwnersOtherLines: a PreUp or PostUp line of the owner's
// besides CelikPanel's is not run, and the journal says so.
func TestVPNGuardNamesTheOwnersOtherLines(t *testing.T) {
	dir := t.TempDir()
	ran := filepath.Join(dir, "ran")
	config := strings.Replace(guardConfig(false), vpnConfigPostDown, "PostUp = /usr/bin/touch "+ran+"\n"+vpnConfigPostDown, 1)
	g := newGuardRun(t, config, true)
	out := g.run()
	if _, err := os.Lstat(ran); err == nil {
		t.Fatal("the owner's line ran")
	}
	if len(g.lines("nft.log")) != 4 || !strings.Contains(out, "1 other PreUp or PostUp line(s)") {
		t.Fatalf("nft %d, journal %q", len(g.lines("nft.log")), out)
	}
}

// TestVPNGuardEveryPutBackWritesItsLine: a put-back is an action, not a
// look: three clearings put back in successive runs write three lines, and
// so does a put-back whose previous finding was also a put-back; a look that
// finds everything loaded writes nothing.
func TestVPNGuardEveryPutBackWritesItsLine(t *testing.T) {
	g := newGuardRun(t, guardConfig(true), true)
	clear := func() {
		for _, name := range []string{"table", "chain.forward", "chain.output", "chain.input", "chain.postrouting", "masquerade.rules"} {
			g.set(name, false)
		}
	}
	for clearing := 1; clearing <= 3; clearing++ {
		out := g.run()
		if strings.Count(out, "\n") != 1 || !strings.Contains(out, "CelikPanel's lines of") || !strings.Contains(out, "put them back") || g.finding() != "reloaded" || g.exit != 0 {
			t.Fatalf("clearing %d: journal %q, finding %q, exit %d", clearing, out, g.finding(), g.exit)
		}
		clear()
	}
	g.run()
	if out := g.run(); out != "" || g.finding() != "loaded" {
		t.Fatalf("a look that finds everything loaded: %q %q", out, g.finding())
	}
	// The masquerade line still owed and completed: a put-back too.
	g.set("chain.postrouting", false)
	g.set("masquerade.rules", false)
	os.WriteFile(g.state, []byte("reloaded\nyes\n"), 0o644)
	if out := g.run(); strings.Count(out, "\n") != 1 || !strings.Contains(out, "put them back") {
		t.Fatalf("the owed masquerade: %q", out)
	}
}

// TestVPNGuardNeverLetsOutWithoutTheLimit sweeps every state the script can
// meet: the table gone or there; 0 to 3 of the limit's chains; the
// masquerade chain absent, empty or holding CelikPanel's rule; the limit's
// line and the masquerade line held exactly or not; the masquerade owed or
// not; no other PreUp or PostUp line or some. The stand-in nft fails the run
// if any command of the masquerade line reaches it while the limit's three
// chains are not all loaded at that moment. Besides: the limit is put back
// only after a clearing of everything with its line held, the masquerade
// line runs only right after that restore or while owed beside a whole
// limit, a put-back writes one line, and a file without the limit's line
// says that the devices are not let out without it.
func TestVPNGuardNeverLetsOutWithoutTheLimit(t *testing.T) {
	filter, masquerade := vpnForwardFilterPreUp("eth0"), vpnConfigPostUpLine("eth0")
	limit := []string{"forward", "output", "input"}
	runs := 0
	for _, filterHeld := range []bool{true, false} {
		for _, masqueradeHeld := range []bool{true, false} {
			for _, others := range []bool{false, true} {
				config := guardConfig(true)
				if !filterHeld {
					config = strings.Replace(config, filter, "#"+filter, 1)
				}
				if !masqueradeHeld {
					config = strings.Replace(config, masquerade, "#"+masquerade, 1)
				}
				if others {
					config = strings.Replace(config, vpnConfigPostDown, "PostUp = true\nPreUp = true\n"+vpnConfigPostDown, 1)
				}
				g := newGuardRun(t, config, true)
				for table := 0; table <= 4; table++ { // 0: gone; 1 to 4: there with table-1 of the limit's chains
					for _, postrouting := range []string{"absent", "empty", "ours"} {
						if table == 0 && postrouting != "absent" {
							continue
						}
						for _, owed := range []bool{false, true} {
							runs++
							name := fmt.Sprintf("filter %v, masquerade %v, others %v, table %d, postrouting %s, owed %v",
								filterHeld, masqueradeHeld, others, table, postrouting, owed)
							for _, file := range []string{"table", "chain.forward", "chain.output", "chain.input", "chain.postrouting",
								"masquerade.rules", "nft.log", "sleep.log", "violation"} {
								g.set(file, false)
							}
							chains := 0
							if table > 0 {
								chains = table - 1
								g.set("table", true)
								for _, chain := range limit[:chains] {
									g.set("chain."+chain, true)
								}
								switch postrouting {
								case "empty":
									g.set("chain.postrouting", true)
								case "ours":
									g.chains("postrouting")
								}
							}
							state := "loaded\n\n"
							if owed {
								state = "loaded\nyes\n"
							}
							if err := os.WriteFile(g.state, []byte(state), 0o644); err != nil {
								t.Fatal(err)
							}
							out := g.run() // fails the test on any violation
							restore := filterHeld && chains == 0
							runMasquerade := postrouting != "ours" && masqueradeHeld && (restore || (owed && chains == 3))
							var want []string
							if restore {
								want = append(want, guardFilterScript())
							}
							if runMasquerade {
								want = append(want, guardMasqueradeCalls...)
							}
							if calls := g.lines("nft.log"); !reflect.DeepEqual(calls, want) || g.exit != 0 {
								t.Fatalf("%s: nft ran %v, want %v, exit %d", name, calls, want, g.exit)
							}
							switch {
							case restore || runMasquerade:
								if g.finding() != "reloaded" || strings.Count(out, "\n") != 1 || !strings.Contains(out, "put them back") {
									t.Fatalf("%s: a put-back: finding %q, journal %q", name, g.finding(), out)
								}
							case g.finding() == "loaded":
								if out != "" || chains != 3 || postrouting != "ours" {
									t.Fatalf("%s: read as loaded: journal %q", name, out)
								}
							default:
								if !strings.HasPrefix(g.finding(), "left:") || strings.Count(out, "\n") != 1 || !strings.Contains(out, "(restarting the VPN runs the file as it is)") {
									t.Fatalf("%s: left: finding %q, journal %q", name, g.finding(), out)
								}
							}
							if notLetOut := !filterHeld && chains == 0 && postrouting != "ours"; notLetOut != strings.Contains(out, "the VPN's devices are not let out to the internet without the limit") {
								t.Fatalf("%s: journal %q", name, out)
							}
							if present := g.present(); restore && (len(present) < 3 || !reflect.DeepEqual(present[:3], limit)) {
								t.Fatalf("%s: the limit is not whole after its restore: %v", name, g.present())
							}
						}
					}
				}
			}
		}
	}
	if runs != 8*26 {
		t.Fatalf("%d states swept", runs)
	}
}
