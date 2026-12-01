//go:build !linux

package main

import (
	"fmt"
	"os"
)

func secureReadConfig(path string) ([]byte, error) {
	return nil, fmt.Errorf("secure managed configuration access is unavailable on this operating system: %s", path)
}

func secureWriteConfig(path string, _ []byte, _ os.FileMode) error {
	return fmt.Errorf("secure managed configuration access is unavailable on this operating system: %s", path)
}

func secureWriteConfigOwnedBy(
	path string,
	_ []byte,
	_ os.FileMode,
	_, _ uint32,
) error {
	return fmt.Errorf("secure managed configuration access is unavailable on this operating system: %s", path)
}

type secureConfigOwner struct {
	uid uint32
	gid uint32
}

func secureWriteConfigExactMode(path string, _ []byte, _ os.FileMode, _ *secureConfigOwner) error {
	return fmt.Errorf("secure managed configuration access is unavailable on this operating system: %s", path)
}

func secureWriteConfigReplacingSnapshot(
	path string,
	_ []byte,
	_ os.FileMode,
	_ *dnsFileSnapshot,
) error {
	return fmt.Errorf("secure managed configuration access is unavailable on this operating system: %s", path)
}

func secureWriteConfigReplacingSnapshotWithOwner(
	path string,
	_ []byte,
	_ os.FileMode,
	_ *dnsFileSnapshot,
	_, _ uint32,
) error {
	return fmt.Errorf("secure managed configuration access is unavailable on this operating system: %s", path)
}

func secureWriteBINDConfigReplacingSnapshot(
	path string,
	_ []byte,
	_ os.FileMode,
	_ *dnsFileSnapshot,
	_ bindConfigOwnerPolicy,
) error {
	return fmt.Errorf("secure managed configuration access is unavailable on this operating system: %s", path)
}

func verifyBINDConfigParentPath(path string, _ bindConfigOwnerPolicy) error {
	return fmt.Errorf("secure managed configuration access is unavailable on this operating system: %s", path)
}

func secureRemoveConfig(path string) error {
	return fmt.Errorf("secure managed configuration access is unavailable on this operating system: %s", path)
}
