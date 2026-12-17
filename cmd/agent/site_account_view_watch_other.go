//go:build !linux

package main

import "context"

// The account view's repair needs Linux (site_account_view_watch_linux.go).
func hostAccountViewRepairOps() accountViewRepairOps {
	return accountViewRepairOps{units: func(context.Context) ([]accountViewTarget, error) { return nil, nil }}
}

func startAccountViewWatcher() (stop func()) { return func() {} }
