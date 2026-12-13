package main

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Slice S3 (13 December 2026): the carried database tool's installed
// question in the catalogue's scans is the Agent's own record (its four
// files present and sealed). The strict scans stop on a record that cannot
// be read (the firewall keeps its rules); the best-effort reading says "not
// installed" then.

// The question itself: not installed, installed, partly installed and an
// unreadable record, through every probe the scans use.
func TestDBManagerCarriedEvidenceIsTheRecord(t *testing.T) {
	f := newDBMFake(t, true, dbmMariaDB)
	saved := dbManagerSys
	dbManagerSys = f.sys
	defer func() { dbManagerSys = saved }()
	svc := core.GetManagedServiceByID(core.DBManagerServiceID)
	if svc == nil {
		t.Fatal("the entry is not listed")
	}
	a := &Agent{}
	inventory := &inventoryStrictServiceStateProbe{ctx: context.Background()}
	ask := func() (bool, bool, bool, error) {
		host, hostErr := hostStrictServiceStateProbe{}.CarriedInstalled(core.DBManagerServiceID)
		inv, invErr := inventory.CarriedInstalled(core.DBManagerServiceID)
		if (hostErr == nil) != (invErr == nil) {
			t.Fatalf("the probes disagree: %v %v", hostErr, invErr)
		}
		return host, inv, a.serviceInstalledWithProfile(svc, hostplatform.Profile{}), hostErr
	}
	if host, inv, best, err := ask(); host || inv || best || err != nil {
		t.Fatalf("never installed: %v %v %v %v", host, inv, best, err)
	}
	dbmInstalled(t, f)
	if host, inv, best, err := ask(); !host || !inv || !best || err != nil {
		t.Fatalf("installed: %v %v %v %v", host, inv, best, err)
	}
	// A file gone: partly installed is not installed.
	if err := os.Remove(f.sys.path(sitesandbox.DBManagerSlice)); err != nil {
		t.Fatal(err)
	}
	if host, inv, best, err := ask(); host || inv || best || err != nil {
		t.Fatalf("partly installed: %v %v %v %v", host, inv, best, err)
	}
	// An unreadable record: no answer for the strict probes, "not
	// installed" for the best-effort reading.
	if err := os.WriteFile(f.sys.recordPath, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, best, err := ask(); err == nil || !errors.Is(err, errDBManagerRecordUnreadable) || best {
		t.Fatalf("unreadable record: %v %v", best, err)
	}
	// Another id is never a carried program.
	if _, err := carriedInstalled("phpmyadmin"); err == nil {
		t.Fatal("another id answered")
	}
}

// The strict discovery lists the tool by its record and stops on an
// unreadable one (fail closed).
func TestStrictServiceDiscoveryAsksTheCarriedRecord(t *testing.T) {
	for _, tc := range []struct {
		name      string
		installed bool
		err       error
	}{
		{"installed", true, nil},
		{"not installed", false, nil},
		{"unreadable", false, errors.New("forced record failure")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			probe := &fakeStrictServiceStateProbe{units: map[string]struct{}{}, packages: map[string]struct{}{}, carried: tc.installed, carriedErr: tc.err}
			ids, err := discoverInstalledServiceIDsStrict(probe, "apt")
			if probe.carriedCalls != 1 {
				t.Fatalf("carried calls %d", probe.carriedCalls)
			}
			switch {
			case tc.err != nil:
				if err == nil || !strings.Contains(err.Error(), "forced record failure") || !strings.Contains(err.Error(), "dbmanager") || ids != nil {
					t.Fatalf("%v %v", ids, err)
				}
			case err != nil:
				t.Fatal(err)
			case slices.Contains(ids, core.DBManagerServiceID) != tc.installed:
				t.Fatalf("%v", ids)
			}
		})
	}
}

// Removal is the Agent's own call: the package preview has nothing to
// simulate and says so (the panel's removal plan reads "carried").
func TestDBManagerRemovalPreviewIsNotAPackageRemoval(t *testing.T) {
	resp := emptyServiceRemovalPreview()
	serviceRemovalPreviewWithOps(context.Background(), &transport.ServiceRemovalPreviewRequest{ID: core.DBManagerServiceID}, &resp,
		serviceUninstallOps{}, func(string) (packageRemovalExecutor, error) {
			t.Fatal("a package executor was asked")
			return packageRemovalExecutor{}, nil
		})
	if resp.State != "unsupported" || len(resp.Remove) != 0 {
		t.Fatalf("%+v", resp)
	}
}
