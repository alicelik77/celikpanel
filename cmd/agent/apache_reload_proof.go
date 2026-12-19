package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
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
// returned success. A worker the master did not have before the reload shows
// that it applied the new configuration.
//
// Apache'nin site dosyası yazımı, yeniden yüklemeden sonra ana süreç korumalı
// görünümünde ve yeni yapılandırmanın işçileriyle çalışırken uygulanmış sayılır.

// apacheAfterReloadWait bounds the wait for the new configuration's
// workers; apacheAfterReloadPoll is how often it looks (test seams).
var (
	apacheAfterReloadWait = 15 * time.Second
	apacheAfterReloadPoll = 100 * time.Millisecond
)

// apacheReloadProof is taken right before a reload: the master and its
// workers then. The function it returns waits for the proof after the
// reload.
func apacheReloadProof() func() error {
	sitesRoot := hostingpath.SitesRoot()
	master, err := apacheMasterPID()
	var before []int
	if err == nil {
		before = apacheWorkersOf(master)
	}
	return func() error { return apacheAfterReload(sitesRoot, master, before) }
}

// apacheAfterReload is the proof after a reload: the same master (a graceful
// restart keeps it) still running in its view, with a worker it did not have
// before; a master that is gone fails at once.
func apacheAfterReload(sitesRoot string, master int, before []int) error {
	deadline := time.Now().Add(apacheAfterReloadWait)
	for {
		err := apacheLinkViewInForce(sitesRoot)
		var notRunning *apacheNotRunningError
		if errors.As(err, &notRunning) {
			return fmt.Errorf("Apache's master stopped after the reload: %w", err)
		}
		if err == nil {
			current, _ := apacheMasterPID()
			if master != 0 && current != master {
				return fmt.Errorf("Apache's master changed from process %d to %d on the reload", master, current)
			}
			for _, worker := range apacheWorkersOf(current) {
				if slices.Contains(before, worker) {
					continue
				}
				inForce, viewErr := processViewInForce(worker, sitesRoot)
				if viewErr == nil && inForce {
					return nil
				}
			}
		}
		if time.Now().After(deadline) {
			if err == nil {
				err = errors.New("no worker of the new configuration started")
			}
			return fmt.Errorf("Apache was not shown running its new configuration within %s: %w", apacheAfterReloadWait, err)
		}
		time.Sleep(apacheAfterReloadPoll)
	}
}

// apacheRestartIntoView starts Apache again after a put-back (systemd's
// unit, which starts it in its protected view) and shows its master and a
// worker in the view.
func apacheRestartIntoView() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if output, err := runServiceMutationCombinedOutput(ctx, "systemctl", "restart", "apache2"); err != nil {
		return fmt.Errorf("systemctl restart apache2 failed or did not finish (%s): %w", apacheReadyFirstLine(output), err)
	}
	return apacheLinkViewProof(ctx, hostingpath.SitesRoot())
}
