//go:build linux

package hostplatform

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFixedExecutableContractsMatchBootstrap(t *testing.T) {
	want := map[string]fixedExecutableContract{
		"apt-get":      {path: "/usr/bin/apt-get"},
		"apt-cache":    {path: "/usr/bin/apt-cache"},
		"dpkg-query":   {path: "/usr/bin/dpkg-query"},
		"pacman":       {path: "/usr/bin/pacman"},
		"dnf":          {path: "/usr/bin/dnf", allowedSymlinkTarget: "/usr/bin/dnf-3"},
		"rpm":          {path: "/usr/bin/rpm"},
		"systemctl":    {path: "/usr/bin/systemctl"},
		"timeout":      {path: "/usr/bin/timeout", gnuBuild: "/usr/bin/gnutimeout"},
		"restorecon":   {path: "/usr/sbin/restorecon"},
		"matchpathcon": {path: "/usr/sbin/matchpathcon"},
		"getenforce":   {path: "/usr/sbin/getenforce"},
	}
	if len(fixedExecutableContracts) != len(want) {
		t.Fatalf("fixed contracts = %#v, want exactly %#v", fixedExecutableContracts, want)
	}
	for role, expected := range want {
		if actual, ok := fixedExecutableContracts[role]; !ok || actual != expected {
			t.Fatalf("fixed contract %q = %#v, %v; want %#v", role, actual, ok, expected)
		}
	}
}

// Ubuntu 26.04 links /usr/bin/timeout to the uutils multicall program (one
// file with more than a hundred hard links) and keeps GNU's single-link build
// as /usr/bin/gnutimeout. The GNU build is chosen only when the fixed path is
// a link and the GNU build is a regular file; every other shape keeps the
// fixed path and its contract, as on every other system.
func TestGNUBuildStandsInOnlyForALinkedFixedPath(t *testing.T) {
	root := t.TempDir()
	write := func(name string) string {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return path
	}
	link := func(name, target string) string {
		path := filepath.Join(root, name)
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
		return path
	}
	multicall := write("coreutils")
	tests := []struct {
		name     string
		contract fixedExecutableContract
		want     string
	}{
		{
			name: "linked path and regular GNU build",
			contract: fixedExecutableContract{
				path: link("timeout-linked", multicall), gnuBuild: write("gnutimeout-regular"),
			},
			want: filepath.Join(root, "gnutimeout-regular"),
		},
		{
			name: "regular path keeps itself",
			contract: fixedExecutableContract{
				path: write("timeout-regular"), gnuBuild: write("gnutimeout-beside-regular"),
			},
		},
		{
			name: "linked path and linked GNU build",
			contract: fixedExecutableContract{
				path:     link("timeout-linked-2", multicall),
				gnuBuild: link("gnutimeout-linked", multicall),
			},
		},
		{
			name: "linked path and no GNU build",
			contract: fixedExecutableContract{
				path: link("timeout-linked-3", multicall), gnuBuild: filepath.Join(root, "absent"),
			},
		},
		{
			name: "linked path and a directory named as the GNU build",
			contract: fixedExecutableContract{
				path: link("timeout-linked-4", multicall), gnuBuild: root,
			},
		},
		{
			name:     "no GNU build in the contract",
			contract: fixedExecutableContract{path: link("timeout-linked-5", multicall)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := gnuBuildInsteadOfLink(test.contract)
			if test.want == "" {
				if ok {
					t.Fatalf("GNU build %q chosen, want the fixed path kept", got)
				}
				return
			}
			if !ok || got != test.want {
				t.Fatalf("GNU build = %q, %v; want %q", got, ok, test.want)
			}
		})
	}
}

// validateFixedExecutable accepts the GNU build's path only where the fixed
// path is a link; elsewhere it is an arbitrary caller path and is refused.
func TestValidateFixedExecutableAcceptsTheGNUBuildOnlyBesideALink(t *testing.T) {
	root := t.TempDir()
	regular := filepath.Join(root, "timeout")
	gnu := filepath.Join(root, "gnutimeout")
	for _, path := range []string{regular, gnu} {
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	saved := fixedExecutableContracts["timeout"]
	t.Cleanup(func() { fixedExecutableContracts["timeout"] = saved })

	fixedExecutableContracts["timeout"] = fixedExecutableContract{path: regular, gnuBuild: gnu}
	err := validateFixedExecutable("timeout", gnu)
	if err == nil || !strings.Contains(err.Error(), "only where") {
		t.Fatalf("GNU build beside a regular fixed path: error = %v, want refusal", err)
	}

	linked := filepath.Join(root, "timeout-linked")
	if err := os.Symlink(regular, linked); err != nil {
		t.Fatal(err)
	}
	fixedExecutableContracts["timeout"] = fixedExecutableContract{path: linked, gnuBuild: gnu}
	err = validateFixedExecutable("timeout", gnu)
	// The temporary folder is not a root-owned chain, so the GNU build is
	// refused by the ordinary fixed-path contract, never by the gate above.
	if err == nil || strings.Contains(err.Error(), "only where") ||
		strings.Contains(err.Error(), "must use fixed executable path") {
		t.Fatalf("GNU build beside a link: error = %v, want only the ordinary contract's refusal", err)
	}
	err = validateFixedExecutable("timeout", filepath.Join(root, "elsewhere"))
	if err == nil || !strings.Contains(err.Error(), "must use fixed executable path") {
		t.Fatalf("arbitrary path: error = %v, want refusal", err)
	}
}

// Beside a link, the GNU build passes only the plain path's own contract: a
// root-owned chain and file with exactly one hard link. This needs root: the
// contract requires root-owned files and directories, which only root can
// create, so without root every case would be refused for the owner alone.
func TestGNUBuildBesideALinkIsHeldToTheFixedPathContract(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("root-owned fixture: only root can create root-owned files and directories")
	}
	root, err := os.MkdirTemp("/root", "gnu-contract-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	multicall := filepath.Join(root, "coreutils")
	gnu := filepath.Join(root, "gnutimeout")
	for _, path := range []string{multicall, gnu} {
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	linked := filepath.Join(root, "timeout")
	if err := os.Symlink(multicall, linked); err != nil {
		t.Fatal(err)
	}
	saved := fixedExecutableContracts["timeout"]
	t.Cleanup(func() { fixedExecutableContracts["timeout"] = saved })
	fixedExecutableContracts["timeout"] = fixedExecutableContract{path: linked, gnuBuild: gnu}

	if err := validateFixedExecutable("timeout", gnu); err != nil {
		t.Fatalf("root-owned single-link GNU build beside a link refused: %v", err)
	}
	second := filepath.Join(root, "second-name")
	if err := os.Link(gnu, second); err != nil {
		t.Fatal(err)
	}
	if err := validateFixedExecutable("timeout", gnu); err == nil || !strings.Contains(err.Error(), "exactly one hard link") {
		t.Fatalf("GNU build with two hard links: error = %v, want the hard-link refusal", err)
	}
	if err := os.Remove(second); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(gnu, 65534, 65534); err != nil {
		t.Fatal(err)
	}
	if err := validateFixedExecutable("timeout", gnu); err == nil || !strings.Contains(err.Error(), "not owned by root") {
		t.Fatalf("GNU build not owned by root: error = %v, want the owner refusal", err)
	}
}

// 25 December 2026: one question of 3 s to a busy systemd stopped a setup and
// made the update check call the server unsupported. A late answer is heard, a
// question without one is asked again, and no answer at all is "not known yet".
func TestSystemdThatAnswersLateIsAskedAgain(t *testing.T) {
	clock := time.Date(2026, 12, 25, 20, 0, 0, 0, time.UTC)
	now := func() time.Time { return clock }
	// answers[i] is how long the i-th question waits for its answer.
	asked := 0
	ask := func(state string, answers ...time.Duration) func(context.Context) ([]byte, error) {
		asked = 0
		return func(ctx context.Context) ([]byte, error) {
			deadline, bounded := ctx.Deadline()
			if !bounded {
				t.Fatal("a systemd that hangs would be waited for without an end")
			}
			needs := answers[min(asked, len(answers)-1)]
			asked++
			if limit := time.Until(deadline).Round(time.Second); needs > limit {
				clock = clock.Add(limit)
				return nil, context.DeadlineExceeded
			}
			clock = clock.Add(needs)
			return []byte(state + "\n"), nil
		}
	}
	pause := func(d time.Duration) { clock = clock.Add(d) }
	if err := askSystemdReady(ask("running", 9*time.Second), now, pause); err != nil || asked != 1 {
		t.Fatalf("an answer after 9 s was refused after %d questions: %v", asked, err)
	}
	if err := askSystemdReady(ask("running", time.Hour, time.Hour, time.Second), now, pause); err != nil || asked != 3 {
		t.Fatalf("the third question was answered, %d were asked: %v", asked, err)
	}
	started := clock
	err := askSystemdReady(ask("running", time.Hour), now, pause)
	if !NoAnswer(err) || !StillStarting(err) || Unsupported(err) || !SaysNoAnswer(err.Error()) {
		t.Fatalf("no answer was reported as %v", err)
	}
	if took := clock.Sub(started); took < 30*time.Second || took > 45*time.Second {
		t.Fatalf("systemd was given up after %s", took)
	}
	// An answer is judged at once, and a boot state is not "no answer".
	if err := askSystemdReady(ask("starting", time.Second), now, pause); NoAnswer(err) || !StillStarting(err) || asked != 1 {
		t.Fatalf("a starting systemd: %v after %d questions", err, asked)
	}
	if err := askSystemdReady(ask("maintenance", time.Second), now, pause); NoAnswer(err) || StillStarting(err) || asked != 1 {
		t.Fatalf("a systemd in maintenance: %v after %d questions", err, asked)
	}
}

func TestValidateSystemdReadinessResultMatchesLifecycleStatusPairs(t *testing.T) {
	for _, valid := range []struct {
		output string
		status int
	}{
		{output: "running\n", status: 0},
		{output: "degraded\n", status: 0},
		{output: "degraded\n", status: 1},
		{output: "running\n\n", status: 0},
	} {
		if err := validateSystemdReadinessResult([]byte(valid.output), valid.status); err != nil {
			t.Fatalf("valid readiness output=%q status=%d rejected: %v", valid.output, valid.status, err)
		}
	}
	for _, invalid := range []struct {
		output string
		status int
	}{
		{output: "running\n", status: 1},
		{output: "running\n", status: 2},
		{output: "degraded\n", status: 2},
		{output: "starting\n", status: 0},
		{output: " running\n", status: 0},
		{output: "running\r\n", status: 0},
		{output: "running\nwarning\n", status: 0},
	} {
		if err := validateSystemdReadinessResult([]byte(invalid.output), invalid.status); err == nil {
			t.Fatalf("invalid readiness output=%q status=%d accepted", invalid.output, invalid.status)
		}
	}
}

func TestValidateGetenforceOutputRequiresExactEnforcingState(t *testing.T) {
	for _, valid := range [][]byte{[]byte("Enforcing"), []byte("Enforcing\n"), []byte("Enforcing\n\n")} {
		if err := validateGetenforceOutput(valid); err != nil {
			t.Fatalf("valid getenforce output %q rejected: %v", valid, err)
		}
	}
	for _, invalid := range [][]byte{
		[]byte("Permissive\n"),
		[]byte("Disabled\n"),
		[]byte(" Enforcing\n"),
		[]byte("Enforcing \n"),
		[]byte("Enforcing\r\n"),
	} {
		if err := validateGetenforceOutput(invalid); err == nil {
			t.Fatalf("invalid getenforce output %q accepted", invalid)
		}
	}
}

func TestValidateFixedExecutableResolutionSymlinkContract(t *testing.T) {
	tests := []struct {
		name      string
		role      string
		path      string
		contract  fixedExecutableContract
		symbolic  bool
		canonical string
		wantError string
	}{
		{
			name: "apt direct", role: "apt-get", path: "/usr/bin/apt-get",
			contract: fixedExecutableContracts["apt-get"], canonical: "/usr/bin/apt-get",
		},
		{
			name: "dnf direct", role: "dnf", path: "/usr/bin/dnf",
			contract: fixedExecutableContracts["dnf"], canonical: "/usr/bin/dnf",
		},
		{
			name: "dnf pinned alternative", role: "dnf", path: "/usr/bin/dnf",
			contract: fixedExecutableContracts["dnf"], symbolic: true, canonical: "/usr/bin/dnf-3",
		},
		{
			name: "dnf arbitrary target", role: "dnf", path: "/usr/bin/dnf",
			contract: fixedExecutableContracts["dnf"], symbolic: true, canonical: "/opt/vendor/dnf",
			wantError: "want /usr/bin/dnf-3",
		},
		{
			name: "apt symlink", role: "apt-get", path: "/usr/bin/apt-get",
			contract: fixedExecutableContracts["apt-get"], symbolic: true, canonical: "/usr/bin/apt-get.real",
			wantError: "must not be symbolic",
		},
		{
			name: "arbitrary caller path", role: "pacman", path: "/usr/local/bin/pacman",
			contract: fixedExecutableContracts["pacman"], canonical: "/usr/local/bin/pacman",
			wantError: "must use fixed executable path /usr/bin/pacman",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateFixedExecutableResolution(
				test.role, test.path, test.contract, test.symbolic, test.canonical,
			)
			if test.wantError == "" && err != nil {
				t.Fatal(err)
			}
			if test.wantError != "" && (err == nil || !strings.Contains(err.Error(), test.wantError)) {
				t.Fatalf("error = %v, want substring %q", err, test.wantError)
			}
		})
	}
}

func TestVerifySELinuxInactiveAtMatchesLifecycleContract(t *testing.T) {
	root := t.TempDir()
	absent := filepath.Join(root, "absent")
	if err := verifySELinuxInactiveAt(absent); err != nil {
		t.Fatalf("inactive SELinux host rejected: %v", err)
	}

	tests := []struct {
		name      string
		content   []byte
		mode      os.FileMode
		wantError string
	}{
		{name: "enforcing", content: []byte("1\n"), mode: 0o600, wantError: "active in enforcing"},
		{name: "permissive", content: []byte("0\n"), mode: 0o600, wantError: "active in permissive"},
		{name: "malformed", content: []byte("Enforcing\n"), mode: 0o600, wantError: "malformed"},
		{name: "multiline", content: []byte("1\n0\n"), mode: 0o600, wantError: "exactly one line"},
		{name: "unterminated", content: []byte("1"), mode: 0o600, wantError: "newline-terminated"},
		{name: "NUL-bearing", content: []byte{'1', 0, '\n'}, mode: 0o600, wantError: "NUL byte"},
		{name: "unreadable-mode", content: []byte("1\n"), mode: 0o000, wantError: "no readable permission bit"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(root, test.name)
			if err := os.WriteFile(path, test.content, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, test.mode); err != nil {
				t.Fatal(err)
			}
			err := verifySELinuxInactiveAt(path)
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("error = %v, want substring %q", err, test.wantError)
			}
		})
	}

	target := filepath.Join(root, "target")
	if err := os.WriteFile(target, []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if err := verifySELinuxInactiveAt(link); err == nil || !strings.Contains(err.Error(), "must not be symbolic") {
		t.Fatalf("symbolic SELinux state error = %v", err)
	}

	directory := filepath.Join(root, "directory")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := verifySELinuxInactiveAt(directory); err == nil || !strings.Contains(err.Error(), "unavailable or unreadable") {
		t.Fatalf("directory SELinux state error = %v", err)
	}
}

// Ubuntu 22.04's systemd 249 creates /run/systemd/private as 0777; v252 and
// later create it as 0700. Both are systemd's own shapes; every other writable
// mode stays refused. The shell copies in install.sh and rollback.sh use the
// same rule.
func TestSystemdPrivateSocketModeAcceptsOnlySystemdShapes(t *testing.T) {
	for _, mode := range []os.FileMode{
		os.ModeSocket | 0o700,
		os.ModeSocket | 0o755,
		os.ModeSocket | 0o600,
		os.ModeSocket | 0o777,
	} {
		if !systemdPrivateSocketModeAllowed(mode) {
			t.Fatalf("systemd socket mode %v refused", mode)
		}
	}
	for _, mode := range []os.FileMode{
		os.ModeSocket | 0o770,
		os.ModeSocket | 0o720,
		os.ModeSocket | 0o702,
		os.ModeSocket | 0o776,
		os.ModeSocket | 0o757,
		os.ModeSocket | os.ModeSticky | 0o777,
		os.ModeSocket | os.ModeSetuid | 0o777,
		os.ModeSocket | os.ModeSetgid | 0o777,
	} {
		if systemdPrivateSocketModeAllowed(mode) {
			t.Fatalf("non-systemd socket mode %v accepted", mode)
		}
	}
}

func TestValidateSystemdPrivateSocketRequiresRootOwner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "private")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o777); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() == 0 {
		if err := os.Chown(path, 1, 1); err != nil {
			t.Fatal(err)
		}
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateSystemdPrivateSocket(path, info); err == nil ||
		!strings.Contains(err.Error(), "root:root") {
		t.Fatalf("non-root-owned 0777 socket path accepted or wrong refusal: %v", err)
	}
	if os.Geteuid() != 0 {
		return
	}
	if err := os.Chown(path, 0, 0); err != nil {
		t.Fatal(err)
	}
	if info, err = os.Lstat(path); err != nil {
		t.Fatal(err)
	}
	if err := validateSystemdPrivateSocket(path, info); err != nil {
		t.Fatalf("root-owned 0777 rejected: %v", err)
	}
	if err := os.Chmod(path, 0o770); err != nil {
		t.Fatal(err)
	}
	if info, err = os.Lstat(path); err != nil {
		t.Fatal(err)
	}
	if err := validateSystemdPrivateSocket(path, info); err == nil {
		t.Fatal("root-owned 0770 accepted")
	}
}
