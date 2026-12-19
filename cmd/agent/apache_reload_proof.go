package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
)

// newAgentApacheGenerator is the Agent's Apache writer: a write counts as
// applied only when Apache runs in its view after the reload; otherwise it
// is put back and Apache is started again.
func newAgentApacheGenerator() (*services.ApacheGenerator, error) {
	apacheGen, err := services.NewApacheGenerator()
	if err != nil {
		return nil, err
	}
	apacheGen.SetApacheRunningProof(apacheReloadProof, apacheRestartIntoView)
	return apacheGen, nil
}

// Fix round 3, decision 3 (D-055, A1a): a write of Apache's site files
// counts as applied only when, after the reload, Apache's master runs in its
// protected view with workers of the new configuration. `systemctl reload
// apache2` returns once the graceful restart is asked for; the master reads
// the new configuration afterwards and, measured on Debian 13 on 19 December
// 2026 with a site whose key did not match its certificate, exits
// ("AH00020: Configuration Failed, exiting") while the reload had already
// returned success.
//
// Slice A1b (review 3B, RB2): the proof is tied to the new generation. The
// master writes its pid file again at the start of every generation, after
// the whole configuration (every certificate and key included) has loaded
// and before it forks that generation's workers (ap_log_pidfile at the start
// of the MPM's run). Measured under load on 19 December 2026 (32 clients,
// workers replaced every 300 connections, 15 good and 3 failing reloads on
// each of Debian 13 and Ubuntu 26.04): every good reload replaced the pid
// file (a new inode, a new modification time, 57-80 ms after the request on
// Debian 13, 190-470 ms on Ubuntu 26.04) and its first workers started in
// the tick of that write or at most 10 ms after it; no worker started
// between the request and the write; a failing reload left the pid file
// as it was. So the proof is: the same master, alive in its view; its pid
// file replaced since the snapshot taken right before the reload; and a
// worker in the view, not among the workers before, whose start (/proc,
// clock ticks since boot) is not before the tick of the pid file's write.
// An old generation's worker started in place of one that exited before the
// write fails the last test; one started in the very tick of the write would
// need the master to load the whole configuration within that tick (10 ms),
// which no measurement came near.
//
// Apache'nin site dosyası yazımı, yeniden yüklemeden sonra ana süreç korumalı
// görünümünde ve yeni kuşağın işçileriyle çalışırken uygulanmış sayılır: ana
// süreç her kuşakta pid dosyasını yeniden yazar, yeni kuşağın işçileri o
// yazımdan sonra başlar.

// apacheAfterReloadWait bounds the wait for the new configuration's
// workers; apacheAfterReloadPoll is how often it looks (test seams).
var (
	apacheAfterReloadWait = 15 * time.Second
	apacheAfterReloadPoll = 100 * time.Millisecond
)

// apacheClockTicks is the kernel's USER_HZ, the unit of a process's start
// time in /proc/<pid>/stat: 100 on every Linux architecture (the ABI).
const apacheClockTicks = 100

// apacheBootOffset is a test seam over apacheBootOffsetNS.
var apacheBootOffset = apacheBootOffsetNS

// apachePIDFileStamp is the pid file's identity: its inode and its
// modification time (nanoseconds, wall clock).
type apachePIDFileStamp struct {
	inode uint64
	mtime int64
	ok    bool
}

func apachePIDFileStampOf(path string) apachePIDFileStamp {
	info, err := os.Stat(path)
	if err != nil {
		return apachePIDFileStamp{}
	}
	stamp := apachePIDFileStamp{mtime: info.ModTime().UnixNano(), ok: true}
	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		stamp.inode = uint64(stat.Ino)
	}
	return stamp
}

// apacheProcessStartTicks is a process's start time: field 22 of
// /proc/<pid>/stat, clock ticks since boot.
func apacheProcessStartTicks(pid int) (int64, bool) {
	stat, err := os.ReadFile(filepath.Join(apacheProcRoot, strconv.Itoa(pid), "stat"))
	if err != nil {
		return 0, false
	}
	end := bytes.LastIndexByte(stat, ')')
	if end < 0 {
		return 0, false
	}
	// After ")": state is field 3, so the start time (22) is the 20th.
	fields := strings.Fields(string(stat[end+1:]))
	if len(fields) < 20 {
		return 0, false
	}
	ticks, err := strconv.ParseInt(fields[19], 10, 64)
	if err != nil {
		return 0, false
	}
	return ticks, true
}

// apacheReloadProof is taken right before a reload: the master, its workers
// and its pid file's identity then. The function it returns waits for the
// proof after the reload.
func apacheReloadProof() func() error {
	return apacheReloadProofAt(hostingpath.SitesRoot())
}

// apacheReloadProofAt is apacheReloadProof for the sites' folder sitesRoot.
func apacheReloadProofAt(sitesRoot string) func() error {
	stamp := apachePIDFileStampOf(apacheMasterPIDFile)
	master, err := apacheMasterPID()
	var before []int
	if err == nil {
		before = apacheWorkersOf(master)
	}
	return func() error { return apacheAfterReload(sitesRoot, master, before, stamp) }
}

// apacheAfterReload is the proof after a reload (above); a master that is
// gone fails at once. When the same master still runs in its view but its
// pid file was never replaced, the reload was not taken: Apache serves the
// generation it served before (services.SiteFileReloadNotTakenError).
func apacheAfterReload(sitesRoot string, master int, before []int, stamp apachePIDFileStamp) error {
	deadline := time.Now().Add(apacheAfterReloadWait)
	for {
		err := apacheLinkViewInForce(sitesRoot)
		var notRunning *apacheNotRunningError
		if errors.As(err, &notRunning) {
			return fmt.Errorf("Apache's master stopped after the reload: %w", err)
		}
		replaced := false
		if err == nil {
			current, _ := apacheMasterPID()
			if master != 0 && current != master {
				return fmt.Errorf("Apache's master changed from process %d to %d on the reload", master, current)
			}
			now := apachePIDFileStampOf(apacheMasterPIDFile)
			replaced = now.ok && (!stamp.ok || now.inode != stamp.inode || now.mtime != stamp.mtime)
			if replaced {
				if apacheNewGenerationWorker(current, before, now, sitesRoot) {
					return nil
				}
				err = errors.New("no worker of the new generation runs in the protected view yet")
			} else {
				err = errors.New("Apache's pid file was not written again, so no new generation started")
			}
		}
		if time.Now().After(deadline) {
			if !replaced && master != 0 && apacheLinkViewInForce(sitesRoot) == nil {
				return &services.SiteFileReloadNotTakenError{Detail: fmt.Sprintf("Apache's master (process %d) runs in its protected view with the generation it ran before; its pid file was not written again within %s", master, apacheAfterReloadWait)}
			}
			return fmt.Errorf("Apache was not shown running its new configuration within %s: %w", apacheAfterReloadWait, err)
		}
		time.Sleep(apacheAfterReloadPoll)
	}
}

// apacheNewGenerationWorker: a worker of master, not among before, that
// started in or after the tick of the pid file's write and runs in the
// protected view.
func apacheNewGenerationWorker(master int, before []int, stamp apachePIDFileStamp, sitesRoot string) bool {
	offset, ok := apacheBootOffset()
	if !ok {
		return false
	}
	tickNS := int64(time.Second) / apacheClockTicks
	writeTick := (stamp.mtime - offset) / tickNS
	for _, worker := range apacheWorkersOf(master) {
		if slices.Contains(before, worker) {
			continue
		}
		started, ok := apacheProcessStartTicks(worker)
		if !ok || started < writeTick {
			continue
		}
		if inForce, err := processViewInForce(worker, sitesRoot); err == nil && inForce {
			return true
		}
	}
	return false
}

// apacheRestartIntoView starts Apache again after a put-back (systemd's
// unit, which starts it in its protected view) and shows its master and a
// worker in the view.
func apacheRestartIntoView() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	return apacheRestartIntoViewWith(ctx, func(commandCtx context.Context, name string, args ...string) ([]byte, error) {
		return runServiceMutationCombinedOutput(commandCtx, name, args...)
	}, func(proofCtx context.Context) error { return apacheLinkViewProof(proofCtx, hostingpath.SitesRoot()) })
}

// apacheReadyUnitWord is systemctl's one word about apache2 (is-active,
// is-enabled), whatever its exit status (both exit non-zero for the
// negative words); "" when it gives none.
func apacheReadyUnitWord(ctx context.Context, run apacheReadyRunner, verb string) string {
	output, _ := run(ctx, "systemctl", verb, "apache2")
	fields := strings.Fields(string(output))
	if len(fields) != 1 {
		return ""
	}
	return fields[0]
}

// apacheUnitSettleWait bounds the wait for apache2's unit to leave a
// transitional state; apacheUnitSettlePoll is how often it looks (test
// seams).
var (
	apacheUnitSettleWait = 5 * time.Second
	apacheUnitSettlePoll = 200 * time.Millisecond
)

// apacheRestartIntoViewWith (fix round 4, review 3B, S1) reads the unit's
// state first and starts nothing an administrator stopped:
//   - failed (Apache's master exited on the reload): restart and prove;
//   - inactive (stopped by someone else during the change): nothing is
//     started; services.SiteFileServerStoppedError, and the batch stays put
//     back;
//   - any other word, or none, after a short wait for a transitional state
//     to settle: not known, without a start.
func apacheRestartIntoViewWith(ctx context.Context, run apacheReadyRunner, proof func(context.Context) error) error {
	deadline := time.Now().Add(apacheUnitSettleWait)
	word := apacheReadyUnitWord(ctx, run, "is-active")
	for (word == "activating" || word == "deactivating" || word == "reloading" || word == "refreshing") && time.Now().Before(deadline) {
		time.Sleep(apacheUnitSettlePoll)
		word = apacheReadyUnitWord(ctx, run, "is-active")
	}
	switch word {
	case "failed":
	case "inactive":
		return &services.SiteFileServerStoppedError{Detail: "systemd says apache2 is inactive"}
	default:
		if word == "" {
			word = "no answer"
		}
		return fmt.Errorf("systemctl is-active apache2 said %q, so whether Apache runs is not known; it was not started", word)
	}
	if output, err := run(ctx, "systemctl", "restart", "apache2"); err != nil {
		return fmt.Errorf("systemctl restart apache2 failed or did not finish (%s): %w", apacheReadyFirstLine(output), err)
	}
	return proof(ctx)
}
