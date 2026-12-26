package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/checkresult"
)

// serviceMutationUnitLimits bound the reading that decides whether a unit was
// enabled or started. probe: one question to systemctl. On a slow server
// systemd was busy for seconds with one listing of the units (2.5 s, Ubuntu
// 26.04, 25 December 2026) and a two-second limit undid an installation that
// had succeeded. unanswered: a question without an answer is asked again until
// this long; then the state is unknown, never "not enabled". answered: how long
// a unit systemd does report on may take to become active.
var serviceMutationUnitLimits = struct {
	probe, unanswered, answered, pause time.Duration
}{10 * time.Second, 30 * time.Second, 8 * time.Second, 200 * time.Millisecond}

var serviceMutationSystemctlResolver = resolveVerifiedSystemctlExecutable

func resolveVerifiedSystemctlExecutable() (string, error) {
	profile, err := verifiedHostProfileForAnyFamily()
	if err != nil {
		return "", err
	}
	return executableForProfile(profile, string(profile.PackageManager), "systemctl")
}

// enableServiceForMutation runs the systemctl client in the mutation process
// group, then verifies the durable systemd state before the ledger step is
// released. Verification deliberately uses a fresh bounded context: PID 1 may
// have accepted the request just before cancellation killed the client.
// enableServiceForMutation, systemctl istemcisini değişiklik süreç grubunda
// çalıştırır ve defter adımı bırakılmadan önce kalıcı systemd durumunu doğrular.
// Doğrulama bilerek yeni ve sınırlı bir bağlam kullanır: iptal istemciyi
// öldürmeden hemen önce PID 1 isteği kabul etmiş olabilir.
func enableServiceForMutation(ctx context.Context, serviceName string, start bool) error {
	systemctl, err := serviceMutationSystemctlResolver()
	if err != nil {
		return fmt.Errorf("resolve verified systemctl: %w", err)
	}
	return enableServiceForMutationWithExecutable(ctx, systemctl, serviceName, start)
}

func enableServiceForMutationWithExecutable(ctx context.Context, systemctl, serviceName string, start bool) error {
	args := []string{"enable", serviceName}
	if start {
		args = []string{"enable", "--now", serviceName}
	}
	out, commandErr := runServiceMutationCombinedOutput(ctx, systemctl, args...)
	verifyErr := verifyServiceMutationUnitWithExecutable(ctx, systemctl, serviceName, start)
	if verifyErr == nil {
		return nil
	}
	if commandErr != nil {
		return fmt.Errorf("systemctl-%s-failed:%v:%s; reconciliation: %v",
			strings.Join(args, "-"), commandErr, strings.TrimSpace(string(out)), verifyErr)
	}
	return verifyErr
}

func verifyServiceMutationUnit(ctx context.Context, serviceName string, wantActive bool) error {
	systemctl, err := serviceMutationSystemctlResolver()
	if err != nil {
		return fmt.Errorf("resolve verified systemctl: %w", err)
	}
	return verifyServiceMutationUnitWithExecutable(ctx, systemctl, serviceName, wantActive)
}

func verifyServiceMutationUnitWithExecutable(ctx context.Context, systemctl, serviceName string, wantActive bool) error {
	limits := serviceMutationUnitLimits
	giveUp := time.Now().Add(limits.unanswered)
	var firstAnswer time.Time
	if ctx == nil {
		ctx = context.Background()
	}
	// Reconciliation must survive cancellation of the mutating client, but it is
	// only a bounded, read-only probe. Shadow the durable execution tracker so a
	// late probe cannot register a new privileged worker after the mutation has
	// already entered cancelling/failed state.
	// Uzlaştırma, değişiklik yapan istemcinin iptalinden sonra da sürebilmelidir;
	// ancak yalnızca süreyle sınırlı, salt-okunur bir kontroldür. Geç kalan bir
	// kontrol, mutation cancelling/failed durumuna girdikten sonra yeni ayrıcalıklı
	// worker kaydedemesin diye kalıcı yürütme tracker'ını gölgele.
	reconcileCtx := context.WithValue(
		context.WithoutCancel(ctx),
		serviceMutationExecutionTrackerKey{},
		(*serviceMutationExecutionTracker)(nil),
	)
	for {
		probeCtx, cancel := context.WithTimeout(reconcileCtx, limits.probe)
		if !wantActive {
			out, err := runServiceMutationCombinedOutput(probeCtx, systemctl, "is-enabled", serviceName)
			ended := probeCtx.Err() != nil
			cancel()
			if err == nil && strings.TrimSpace(string(out)) == "enabled" {
				return nil
			}
			if ended {
				if time.Now().Before(giveUp) {
					time.Sleep(limits.pause)
					continue
				}
				// systemctl did not answer in time: unknown, not "not enabled".
				return checkresult.Incomplete(fmt.Errorf("%s: systemctl is-enabled did not answer in time", serviceName))
			}
			return fmt.Errorf("%s did not become enabled", serviceName)
		}

		out, err := runServiceMutationCombinedOutput(
			probeCtx,
			systemctl, "show", serviceName,
			"--property=ActiveState,SubState,Result,ConditionResult",
			"--no-pager",
		)
		lastUnanswered := err != nil && (probeCtx.Err() != nil || strings.TrimSpace(string(out)) == "")
		cancel()
		state := string(out)
		if err == nil && strings.Contains(state, "ActiveState=active") {
			return nil
		}
		if strings.Contains(state, "ActiveState=failed") ||
			strings.Contains(state, "ConditionResult=no") {
			return fmt.Errorf("%s did not become active (%s)", serviceName, firstLine(state))
		}
		if lastUnanswered {
			if time.Now().After(giveUp) {
				// The last reading never came (systemctl or D-Bus timed
				// out): the unit's state is unknown, not "inactive".
				return checkresult.Incomplete(fmt.Errorf("%s: systemctl show did not answer in time", serviceName))
			}
		} else {
			if firstAnswer.IsZero() {
				firstAnswer = time.Now()
			}
			if time.Since(firstAnswer) > limits.answered {
				return fmt.Errorf("%s did not become active (%s)", serviceName, firstLine(state))
			}
		}
		time.Sleep(limits.pause)
	}
}
