package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/services"
)

// A1b (review 3B, RB2): the proof after a reload is tied to the new
// generation, over a fake /proc: the same master in its view, its pid file
// written again since the snapshot, and a worker that started in or after the
// tick of that write. The clock is a seam: boot is at the wall time "boot",
// so a start tick t is the wall time boot + t*10ms.

type fakeGeneration struct {
	t     *testing.T
	proc  string
	sites string
	boot  time.Time
}

func newFakeGeneration(t *testing.T) *fakeGeneration {
	t.Helper()
	g := &fakeGeneration{t: t, proc: t.TempDir(), sites: "/var/www/celikpanel/sites", boot: time.Unix(1_800_000_000, 0)}
	run := t.TempDir()
	oldProc, oldPID, oldOffset := apacheProcRoot, apacheMasterPIDFile, apacheBootOffset
	oldWait, oldPoll := apacheAfterReloadWait, apacheAfterReloadPoll
	apacheProcRoot, apacheMasterPIDFile = g.proc, filepath.Join(run, "apache2.pid")
	apacheBootOffset = func() (int64, bool) { return g.boot.UnixNano(), true }
	apacheAfterReloadWait, apacheAfterReloadPoll = 300*time.Millisecond, 10*time.Millisecond
	t.Cleanup(func() {
		apacheProcRoot, apacheMasterPIDFile, apacheBootOffset = oldProc, oldPID, oldOffset
		apacheAfterReloadWait, apacheAfterReloadPoll = oldWait, oldPoll
	})
	return g
}

// process writes /proc/<pid> with a full stat line (start time, field 22, in
// ticks) and a mount table with or without the view.
func (g *fakeGeneration) process(pid, parent int, startTick int64, view bool) {
	g.t.Helper()
	dir := filepath.Join(g.proc, strconv.Itoa(pid))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		g.t.Fatal(err)
	}
	fields := []string{strconv.Itoa(pid), "(apache2)", "S", strconv.Itoa(parent)}
	for len(fields) < 21 {
		fields = append(fields, "0")
	}
	fields = append(fields, strconv.FormatInt(startTick, 10), "0", "0")
	flag := ""
	if view {
		flag = ",nosymfollow"
	}
	table := "22 1 8:1 / / rw,relatime - ext4 /dev/sda1 rw\n61 22 8:1 /var/www/celikpanel/sites " + g.sites + " rw" + flag + ",relatime - ext4 /dev/sda1 rw\n"
	for name, content := range map[string]string{"comm": "apache2\n", "stat": strings.Join(fields, " ") + "\n", "mountinfo": table} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			g.t.Fatal(err)
		}
	}
}

// writePIDFile writes the pid file again (a new inode) with its modification
// time at tick.
func (g *fakeGeneration) writePIDFile(master int, tick int64) {
	g.t.Helper()
	pending := apacheMasterPIDFile + ".new"
	if err := os.WriteFile(pending, []byte(strconv.Itoa(master)+"\n"), 0o644); err != nil {
		g.t.Fatal(err)
	}
	at := g.boot.Add(time.Duration(tick) * 10 * time.Millisecond)
	if err := os.Chtimes(pending, at, at); err != nil {
		g.t.Fatal(err)
	}
	if err := os.Rename(pending, apacheMasterPIDFile); err != nil {
		g.t.Fatal(err)
	}
}

func (g *fakeGeneration) gone(pid int) {
	_ = os.RemoveAll(filepath.Join(g.proc, strconv.Itoa(pid)))
}

func TestApacheReloadProofIsTiedToTheNewGeneration(t *testing.T) {
	const master = 812
	cases := []struct {
		name string
		// after the snapshot: what the reload did
		reload func(g *fakeGeneration)
		check  func(t *testing.T, err error)
	}{
		{"a new generation: the pid file written again and a worker started in the tick of the write", func(g *fakeGeneration) {
			g.gone(913)
			g.writePIDFile(master, 5000)
			g.process(950, master, 5000, true)
		}, func(t *testing.T, err error) {
			if err != nil {
				t.Fatalf("the new generation must pass: %v", err)
			}
		}},
		{"a new generation's worker started after the write", func(g *fakeGeneration) {
			g.writePIDFile(master, 5000)
			g.process(951, master, 5003, true)
		}, func(t *testing.T, err error) {
			if err != nil {
				t.Fatalf("%v", err)
			}
		}},
		{"an old generation's worker started in place of one that exited, before the write", func(g *fakeGeneration) {
			g.gone(913)
			g.process(952, master, 4990, true)
			g.writePIDFile(master, 5000)
		}, func(t *testing.T, err error) {
			if err == nil || !strings.Contains(err.Error(), "no worker of the new generation") {
				t.Fatalf("a worker that started before the write is the old generation's: %v", err)
			}
		}},
		{"only the workers there before", func(g *fakeGeneration) {
			g.writePIDFile(master, 5000)
		}, func(t *testing.T, err error) {
			if err == nil || !strings.Contains(err.Error(), "no worker of the new generation") {
				t.Fatalf("%v", err)
			}
		}},
		{"a new generation's worker outside the view", func(g *fakeGeneration) {
			g.writePIDFile(master, 5000)
			g.process(953, master, 5001, false)
		}, func(t *testing.T, err error) {
			if err == nil {
				t.Fatal("a worker outside the view is not the proof")
			}
		}},
		{"a worker that started after the reload while the pid file was never written: not taken", func(g *fakeGeneration) {
			g.process(954, master, 5001, true)
		}, func(t *testing.T, err error) {
			var notTaken *services.SiteFileReloadNotTakenError
			if !errors.As(err, &notTaken) || !strings.Contains(err.Error(), "runs in its protected view with the generation it ran before") {
				t.Fatalf("the same master with its old pid file did not take the reload: %v", err)
			}
		}},
		{"the master exited (a pair that does not load: AH00020)", func(g *fakeGeneration) {
			g.gone(master)
			g.gone(913)
		}, func(t *testing.T, err error) {
			var notTaken *services.SiteFileReloadNotTakenError
			if err == nil || errors.As(err, &notTaken) || !strings.Contains(err.Error(), "Apache's master stopped after the reload") {
				t.Fatalf("%v", err)
			}
		}},
		{"another master", func(g *fakeGeneration) {
			g.process(990, 1, 5000, true)
			g.writePIDFile(990, 5000)
			g.process(991, 990, 5001, true)
		}, func(t *testing.T, err error) {
			if err == nil || !strings.Contains(err.Error(), "changed from process 812 to 990") {
				t.Fatalf("%v", err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newFakeGeneration(t)
			g.process(master, 1, 100, true)
			g.process(913, master, 200, true)
			g.writePIDFile(master, 100)
			proof := apacheReloadProofAt(g.sites)
			tc.reload(g)
			tc.check(t, proof())
		})
	}
}

// The clock is read: without it no worker is shown to be the new
// generation's (never a pass on a guess).
func TestApacheReloadProofWithoutTheClockShowsNoNewGeneration(t *testing.T) {
	g := newFakeGeneration(t)
	apacheBootOffset = func() (int64, bool) { return 0, false }
	g.process(812, 1, 100, true)
	g.writePIDFile(812, 100)
	proof := apacheReloadProofAt(g.sites)
	g.writePIDFile(812, 5000)
	g.process(950, 812, 5001, true)
	if err := proof(); err == nil {
		t.Fatal("without the clock the proof must not pass")
	}
}
