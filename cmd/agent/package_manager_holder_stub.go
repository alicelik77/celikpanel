//go:build !linux

package main

import "github.com/alicelik/celikpanel/internal/transport"

// packageManagerHolderProbe names no holder off Linux (package_manager_holder_linux.go).
var packageManagerHolderProbe = func() *transport.PackageManagerHolder { return nil }
