//go:build linux

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
	"golang.org/x/sys/unix"
)

// D-053 (14 December 2026, S2): what an account stores in its start folder's
// temporary folder cannot be hidden from the disk count. The count has no
// depth at which it gives up, and a folder too large to count is said as
// such, with what was counted before: never "partial, nothing happens".

const tenMB = 10 << 20

// makeAccessTmp makes <base>/root/tmp with a 10 MB file and a chain of depth
// folders with a file at the bottom (by descriptor: a path that long cannot
// be named).
func makeAccessTmp(t *testing.T, depth int) (root, tmp string) {
	t.Helper()
	base := t.TempDir()
	root = filepath.Join(base, "root")
	tmp = filepath.Join(root, "tmp")
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "big"), make([]byte, tenMB), 0o644); err != nil {
		t.Fatal(err)
	}
	fd, err := unix.Open(tmp, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < depth; i++ {
		if err := unix.Mkdirat(fd, "d", 0o755); err != nil {
			unix.Close(fd)
			t.Fatal(err)
		}
		next, err := unix.Openat(fd, "d", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		unix.Close(fd)
		if err != nil {
			t.Fatal(err)
		}
		fd = next
	}
	file, err := unix.Openat(fd, "deep", unix.O_CREAT|unix.O_WRONLY|unix.O_CLOEXEC, 0o644)
	unix.Close(fd)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := unix.Write(file, make([]byte, 1<<20)); err != nil {
		unix.Close(file)
		t.Fatal(err)
	}
	unix.Close(file)
	return root, tmp
}

// A deep chain beside a 10 MB file: everything is counted, at any depth.
func TestAccessStorageCountsAtAnyDepth(t *testing.T) {
	trustTestOwner(t)
	root, _ := makeAccessTmp(t, 3000)
	got, err := measureAccessStorageIn(root, "example.com")
	if err != nil {
		t.Fatalf("a deep chain is counted to its end: %v", err)
	}
	if got < tenMB+1<<20 {
		t.Fatalf("counted %d bytes: the 10 MB file and the deepest file are in the sum", got)
	}
}

// 250 001 entries and a deep chain beside a 10 MB file: the count cannot
// finish, so the answer says so with its typed state and keeps what it
// counted; through the disk measurement the site is named as too large to
// count (which restricts on the Panel) and the bytes stay in the sum.
func TestAccessStorageTooLargeToCountIsSaidAndKeepsWhatWasCounted(t *testing.T) {
	trustTestOwner(t)
	root, tmp := makeAccessTmp(t, 300)
	many := filepath.Join(tmp, "many")
	if err := os.Mkdir(many, 0o755); err != nil {
		t.Fatal(err)
	}
	dir, err := unix.Open(many, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i <= treeWalkMaxEntries; i++ {
		file, err := unix.Openat(dir, "f"+strconv.Itoa(i), unix.O_CREAT|unix.O_WRONLY|unix.O_CLOEXEC, 0o644)
		if err != nil {
			unix.Close(dir)
			t.Fatal(err)
		}
		unix.Close(file)
	}
	unix.Close(dir)

	got, err := measureAccessStorageIn(root, "example.com")
	if !errors.Is(err, errAccessStorageTooLarge) {
		t.Fatalf("want the typed too-large state, got %d bytes and %v", got, err)
	}

	// Through the disk measurement: the site is named as too large to count
	// (the Panel restricts on it) and the bytes counted before the count
	// stopped stay in the sum (a fixed number here: which entries a real
	// walk reaches first depends on the file system's order).
	oldWalk, oldLstat, oldAccess := diskUsageWalk, diskUsageLstat, diskUsageAccessStorage
	t.Cleanup(func() { diskUsageWalk, diskUsageLstat, diskUsageAccessStorage = oldWalk, oldLstat, oldAccess })
	diskUsageLstat = func(string) (os.FileInfo, error) { return nil, nil }
	diskUsageWalk = func(context.Context, string) (int64, error) { return 100, nil }
	diskUsageAccessStorage = func(string, string) (int64, error) {
		_, err := measureAccessStorageIn(root, "example.com")
		return tenMB, err
	}
	var resp transport.SubscriptionDiskUsageResponse
	if err := (&Agent{}).SubscriptionDiskUsageV1(&transport.SubscriptionDiskUsageRequest{SubscriptionID: 3,
		Sites: []string{"example.com"}}, &resp); err != nil {
		t.Fatal(err)
	}
	if strings.Join(resp.Unknown, "|") != transport.DiskUnknownAccessTooLarge+"example.com" {
		t.Fatalf("unknown %q: the site is named as too large to count", resp.Unknown)
	}
	if resp.WebBytes != 100+tenMB {
		t.Fatalf("web bytes %d, want the home and the bytes counted before the count stopped", resp.WebBytes)
	}
}
