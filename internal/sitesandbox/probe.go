package sitesandbox

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Runner runs the probe's read-only commands. The Agent and the escape-test
// kit use HostRunner; tests replace it.
type Runner interface {
	// Run runs name with args, stdin as its input, and returns its
	// combined output.
	Run(ctx context.Context, stdin, name string, args ...string) ([]byte, error)
	// Exists reports whether a path exists.
	Exists(path string) bool
	// ReadFile reads a small file (11 Dec 2026: /etc/resolv.conf and
	// systemd's /run/systemd/container).
	ReadFile(path string) ([]byte, error)
}

// HostRunner runs commands on this host.
type HostRunner struct{}

func (HostRunner) Run(ctx context.Context, stdin, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	return cmd.CombinedOutput()
}

func (HostRunner) Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// ReadFile reads at most 64 KiB of path.
func (HostRunner) ReadFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, 64<<10))
}

// CgroupControllers exists only on the unified (v2) hierarchy.
const CgroupControllers = "/sys/fs/cgroup/cgroup.controllers"

// Probe reads what this host can enforce. It changes nothing: systemd is
// asked for its version, the cgroup mount is looked at, nftables checks
// the egress table with --check, which applies nothing, and two files are
// read: the name servers /etc/resolv.conf names (ResolverInBlock) and
// systemd's own word that it runs inside a container (Container).
func Probe(ctx context.Context, r Runner) Caps {
	var c Caps
	if out, err := r.Run(ctx, "", "systemctl", "--version"); err == nil {
		c.SystemdVersion, c.BPFFramework = ParseSystemctlVersion(string(out))
	}
	c.CgroupV2 = r.Exists(CgroupControllers)
	c.ResolverInBlock = ResolverInDenied(HostResolvers(r.ReadFile))
	if raw, err := r.ReadFile(ContainerFile); err == nil {
		c.Container = containerName(raw)
	}
	if r.Exists(NFT) {
		// The larger form (with the submission exception) is checked, so
		// both forms the Agent may write are known to load.
		if _, err := r.Run(ctx, EgressRulesetWith(true), NFT, "--check", "-f", "-"); err == nil {
			c.NFTSocketCgroup = true
		} else if !nftRefused(ctx, err) {
			// Fix round 1 of the database tool's part D: no answer is not
			// "cannot" (Caps.EgressAnswer).
			c.NFTCheckUnanswered = err.Error()
		}
	}
	return c
}

// nftRefused says whether a failed nft --check is nft's own answer: nft ran
// to its end and exited with a status of its own while the call's time had
// not run out. A command that could not be started, was killed by a signal or
// ran out of time gave no answer.
func nftRefused(ctx context.Context, err error) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() > 0 && ctx.Err() == nil
}
