package main

import (
	"context"
	"errors"

	"github.com/alicelik/celikpanel/internal/transport"
)

// A first BIND install that failed after its activation had begun (lab of 25
// December 2026: `systemctl is-enabled` did not answer in time on a slow
// server). The activation had lifted the install guard's masks and enabled the
// unit; its rollback put the unit files back, and because named.service did
// not exist before this install, that means stopped, disabled and without a
// mask, with the packages left as the rollback standby. The sealed proof wants
// the guard's masks and the never-placed proof wants the packages gone, so
// neither could pass: the setup page stayed paused for good, and the command
// it named found nothing left to settle.
//
// This is the same claim for the host that rollback actually leaves. It is
// asked only when no switch journal and no engine state exist and the install
// receipt is this exact request's (the caller checks both first): BIND was not
// there before and was not adopted, neither unit name is enabled, masked,
// failed or active, and the proof the rollback itself runs before it puts the
// configuration back holds: inactive/dead, no process, an empty cgroup, no
// public port-53 listener, read twice. The unit files are read before and
// after it.
//
// Etkinleştirmesi başlamışken başarısız olan ilk BIND kurulumu geri alındığında
// birim durmuş, devre dışı ve maskesiz kalır; paketler yedek olarak durur. Aynı
// iddia, bu geri almanın gerçekten bıraktığı sunucu için kanıtlanır.

type dnsEngineStoppedAgainOps struct {
	targetUnits func() ([]bindInstallUnitState, error)
	stopped     func() error
}

func verifyBINDInstallStoppedAgainWithOps(
	install dnsEngineInstallOwnershipReceipt,
	ops dnsEngineStoppedAgainOps,
) (bool, error) {
	if ops.targetUnits == nil || ops.stopped == nil {
		return false, errors.New("stopped-again BIND install proof operations are incomplete")
	}
	if install.Engine != transport.DNSEngineBIND || install.AdoptedPresent || len(install.MissingBefore) == 0 {
		return false, nil
	}
	putBack := func() (bool, error) {
		units, err := ops.targetUnits()
		if err != nil {
			return false, err
		}
		loaded := false
		for _, unit := range units {
			switch {
			case unit.activeState != "inactive":
				return false, nil
			case unit.loadState == "loaded" && unit.unitFileState == "disabled":
				loaded = true
			case unit.loadState == "not-found" && unit.unitFileState == "":
			default:
				return false, nil
			}
		}
		return loaded, nil
	}
	if ok, err := putBack(); err != nil || !ok {
		return false, err
	}
	// A proof that does not hold leaves the outcome it had: not sealed.
	if ops.stopped() != nil {
		return false, nil
	}
	return putBack()
}

func verifyBINDInstallStoppedAgain(
	ctx context.Context,
	target transport.DNSEngine,
	install dnsEngineInstallOwnershipReceipt,
	host dnsEngineRollbackTargetHost,
) (bool, error) {
	if target != transport.DNSEngineBIND || host.Systemctl == "" ||
		install.PackageManager != string(host.PackageManager) {
		return false, nil
	}
	proofCtx, cancel := context.WithTimeout(ctx, dnsRuntimeInspectionTimeout)
	defer cancel()
	guard := dnsSystemdStateGuard(host.Systemctl)
	return verifyBINDInstallStoppedAgainWithOps(install, dnsEngineStoppedAgainOps{
		targetUnits: func() ([]bindInstallUnitState, error) {
			units := make([]bindInstallUnitState, 0, 2)
			for _, name := range []string{"named.service", "bind9.service"} {
				state, err := guard.inspect(proofCtx, name)
				if err != nil {
					return nil, err
				}
				units = append(units, state)
			}
			return units, nil
		},
		stopped: func() error {
			return verifyBINDTargetStoppedBeforeConfigRestore(proofCtx, host.Systemctl, true)
		},
	})
}
