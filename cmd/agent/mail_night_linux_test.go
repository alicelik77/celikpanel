//go:build linux

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/alicelik/celikpanel/internal/transport"
)

const nightTestAddress = "info@example.test"

// configureNightTest gives the mail root and the mailbox's folder.
func configureNightTest(t *testing.T) (root, box string) {
	t.Helper()
	configureMailMutationTest(t)
	withLifecycleTestBuild(t)
	root = mailRootDir
	box = filepath.Join(root, "example.test", "info")
	savedHas, savedFree, savedClock, savedSwept, savedExport := mailStoreHasDovecot, mailNightFreeBytes, mailNightClock, mailNightSwept, webmailMailboxExport
	mailStoreHasDovecot = func() bool { return true }
	mailNightFreeBytes = func(*os.File) (int64, error) { return 100 << 30, nil }
	mailNightSwept = time.Time{}
	webmailMailboxExport = func(context.Context, string) ([]byte, []byte, error) { return nil, nil, nil }
	t.Cleanup(func() {
		mailStoreHasDovecot, mailNightFreeBytes, mailNightClock, mailNightSwept, webmailMailboxExport = savedHas, savedFree, savedClock, savedSwept, savedExport
		mailNightAfterFolder = func(int, string, string) {}
	})
	for _, dir := range []string{"cur", "new", "tmp", ".Sent/cur", ".Sent/new", ".Sent/tmp"} {
		if err := os.MkdirAll(filepath.Join(box, dir), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return root, box
}

func nightMessage(t *testing.T, box, name, text string) {
	t.Helper()
	path := filepath.Join(box, name)
	holdingTestFile(t, path, text)
	old := time.Now().Add(-time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
}

func nightRequest(domainID, accountID int, kind string) *transport.MailNightMakeRequest {
	return &transport.MailNightMakeRequest{ExpectedBuildCommit: buildCommit, DomainID: domainID, AccountID: accountID, Kind: kind,
		Account: transport.MailNightAccount{Address: nightTestAddress, PasswordHash: "{SCHEME}hash", QuotaMB: 1024, ForwardTo: []string{"other@example.test"}}}
}

func makeNight(t *testing.T, domainID, accountID int) transport.MailNightMakeResponse {
	t.Helper()
	var resp transport.MailNightMakeResponse
	if err := (&Agent{}).MailNightMakeV1(nightRequest(domainID, accountID, transport.MailNightKindNight), &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

func finishNight(t *testing.T, domainID, accountID int, token string, keep bool, nights int) transport.MailNightFinishResponse {
	t.Helper()
	var resp transport.MailNightFinishResponse
	if err := (&Agent{}).MailNightFinishV1(&transport.MailNightFinishRequest{ExpectedBuildCommit: buildCommit,
		DomainID: domainID, AccountID: accountID, Token: token, Keep: keep, Nights: nights}, &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

// keptNight makes one whole copy and answers its folder.
func keptNight(t *testing.T, root string, domainID, accountID, nights int) (string, transport.MailNightFinishResponse) {
	t.Helper()
	made := makeNight(t, domainID, accountID)
	if made.Code != "" {
		t.Fatalf("make: %+v", made)
	}
	kept := finishNight(t, domainID, accountID, made.Token, true, nights)
	if !kept.Kept {
		t.Fatalf("finish: %+v", kept)
	}
	return filepath.Join(root, mailNightsFolder, fmt.Sprintf("d%d/m%d", domainID, accountID), made.Token), kept
}

func nightFiles(t *testing.T, dir string) []string {
	t.Helper()
	out := []string{}
	if err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			name, _ := filepath.Rel(dir, path)
			out = append(out, name)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestMailNightHoldsMessagesSmallFilesAndTheAccount(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "one")
	nightMessage(t, box, "new/2.b", "two")
	nightMessage(t, box, ".Sent/cur/3.c:2,S", "three")
	nightMessage(t, box, "tmp/unfinished", "half")
	for name, text := range map[string]string{"subscriptions": "Sent\n", "dovecot-uidlist": "3 V1 N3\n1 :1.a\n2 :2", "dovecot-uidvalidity": "1",
		"dovecot.index": "x", ".Sent/dovecot.index.cache": "x", ".Sent/dovecot-uidlist": "3 V1\n", "maildirsize": "1", "fts-flatcurve/i": "x",
		"sieve/own.sieve": "keep;", "sieve/own.svbin": "x"} {
		holdingTestFile(t, filepath.Join(box, name), text)
	}
	if err := os.Symlink("sieve/own.sieve", filepath.Join(box, "dovecot.sieve")); err != nil {
		t.Fatal(err)
	}
	copied, held := keptNight(t, root, 7, 31, 14)
	want := []string{".Sent/cur/3.c:2,S", ".Sent/dovecot-uidlist", "cur/1.a:2,S", "dovecot-uidlist", "dovecot-uidvalidity", "new/2.b", "sieve/own.sieve", "subscriptions"}
	if got := nightFiles(t, filepath.Join(copied, "mail")); !slices.Equal(got, want) {
		t.Fatalf("files = %q, want %q", got, want)
	}
	if raw, _ := os.ReadFile(filepath.Join(copied, "mail", "dovecot-uidlist")); string(raw) != "3 V1 N3\n1 :1.a\n" {
		t.Fatalf("a line that was being written was kept: %q", raw)
	}
	// A message costs no second disk space: it is the same file.
	a, _ := os.Stat(filepath.Join(box, "cur/1.a:2,S"))
	b, err := os.Stat(filepath.Join(copied, "mail/cur/1.a:2,S"))
	if err != nil || !os.SameFile(a, b) {
		t.Fatalf("not the same file: %v", err)
	}
	c, _ := os.Stat(filepath.Join(box, "subscriptions"))
	d, _ := os.Stat(filepath.Join(copied, "mail/subscriptions"))
	if os.SameFile(c, d) {
		t.Fatal("a file that changes must be really copied")
	}
	var manifest mailNightManifest
	raw, _ := os.ReadFile(filepath.Join(copied, mailNightManifestFile))
	if err := json.Unmarshal(raw, &manifest); err != nil || manifest.Messages != 3 || manifest.Address != nightTestAddress ||
		manifest.AccountID != 31 || manifest.ActiveFilter != "sieve/own.sieve" || manifest.LeftOut != 0 {
		t.Fatalf("manifest = %s %v", raw, err)
	}
	info, err := os.Stat(filepath.Join(copied, mailNightAccountFile))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("account file: %v %v", info, err)
	}
	raw, _ = os.ReadFile(filepath.Join(copied, mailNightAccountFile))
	var account transport.MailNightAccount
	if json.Unmarshal(raw, &account) != nil || account.PasswordHash != "{SCHEME}hash" || account.ForwardTo[0] != "other@example.test" {
		t.Fatalf("account = %s", raw)
	}
	top, _ := os.Stat(filepath.Join(root, mailNightsFolder))
	if top.Mode().Perm() != 0o700 {
		t.Fatalf("the folder of the copies is open to others: %v", top.Mode())
	}
	if held.Copies != 1 || held.Bytes < 0 {
		t.Fatalf("held = %+v", held)
	}
	// The mailbox itself is as it was.
	if _, err := os.Stat(filepath.Join(box, "tmp/unfinished")); err != nil {
		t.Fatal(err)
	}
}

func TestMailNightLeavesLinksPipesAndForeignFilesOut(t *testing.T) {
	root, box := configureNightTest(t)
	secret := filepath.Join(t.TempDir(), "secret")
	holdingTestFile(t, secret, "SECRET")
	holdingTestFile(t, filepath.Join(filepath.Dir(secret), "cur", "x"), "SECRET")
	nightMessage(t, box, "cur/1.a:2,S", "one")
	for from, to := range map[string]string{
		"cur/9.link:2,":    secret,
		".Linked":          filepath.Dir(secret),
		".Half/cur":        filepath.Join(filepath.Dir(secret), "cur"),
		"dovecot-keywords": secret, "subscriptions": secret,
		"sieve/x.sieve": secret,
	} {
		path := filepath.Join(box, from)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(to, path); err != nil {
			t.Fatal(err)
		}
	}
	for _, pipe := range []string{"cur/8.pipe:2,", "dovecot-uidlist", ".Sent/new/7.pipe"} {
		if err := unix.Mkfifo(filepath.Join(box, pipe), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(box, "cur/6.folder:2,"), 0o700); err != nil {
		t.Fatal(err)
	}
	want := 10
	if os.Geteuid() == 0 {
		foreign := filepath.Join(box, "cur/5.foreign:2,")
		nightMessage(t, box, "cur/5.foreign:2,", "root's")
		if err := os.Chown(foreign, 12345, 12345); err != nil {
			t.Fatal(err)
		}
		want++
	}
	copied, _ := keptNight(t, root, 7, 31, 14)
	if got := nightFiles(t, filepath.Join(copied, "mail")); !slices.Equal(got, []string{"cur/1.a:2,S"}) {
		t.Fatalf("files = %q", got)
	}
	var manifest mailNightManifest
	raw, _ := os.ReadFile(filepath.Join(copied, mailNightManifestFile))
	if json.Unmarshal(raw, &manifest) != nil || manifest.LeftOut != want {
		t.Fatalf("left out = %d, want %d", manifest.LeftOut, want)
	}
}

func TestMailNightRefusesALinkedMailbox(t *testing.T) {
	_, box := configureNightTest(t)
	away := filepath.Join(t.TempDir(), "away")
	if err := os.Rename(box, away); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(away, box); err != nil {
		t.Fatal(err)
	}
	if made := makeNight(t, 7, 31); made.Code != transport.MailNightCodeUnsafeFolder || made.Token != "" {
		t.Fatalf("made = %+v", made)
	}
}

// Messages that arrive, are renamed, moved and deleted between the steps of
// the copy: whatever was there from the beginning to the end is in it.
func TestMailNightMissesNothingWhileTheMailboxChanges(t *testing.T) {
	root, box := configureNightTest(t)
	for i := 0; i < 40; i++ {
		nightMessage(t, box, fmt.Sprintf("cur/%d.m:2,", i), fmt.Sprint(i))
	}
	mailNightAfterFolder = func(pass int, folder, sub string) {
		if pass != 1 {
			return
		}
		switch folder + "/" + sub {
		case "/new":
			// Read while the copy is between new and cur; a delivery; and one
			// moved to a folder that is looked at later.
			_ = os.Rename(filepath.Join(box, "cur/1.m:2,"), filepath.Join(box, "cur/1.m:2,S"))
			nightMessage(t, box, "new/100.late", "late")
			_ = os.Rename(filepath.Join(box, "cur/2.m:2,"), filepath.Join(box, ".Sent/cur/200.moved:2,S"))
			_ = os.Remove(filepath.Join(box, "cur/3.m:2,"))
		case ".Sent/cur":
			// Moved out of a folder already looked at.
			_ = os.Rename(filepath.Join(box, ".Sent/cur/200.moved:2,S"), filepath.Join(box, "cur/201.moved:2,S"))
		}
	}
	copied, _ := keptNight(t, root, 7, 31, 14)
	have := map[string]bool{}
	for _, name := range nightFiles(t, filepath.Join(copied, "mail")) {
		raw, _ := os.ReadFile(filepath.Join(copied, "mail", name))
		have[string(raw)] = true
	}
	for i := 0; i < 40; i++ {
		if i != 3 && !have[fmt.Sprint(i)] {
			t.Fatalf("message %d is missing", i)
		}
	}
	if !have["late"] {
		t.Fatal("the old-dated message found by the second look is missing")
	}
}

func TestMailNightGivesUpOnAMailboxThatNeverRests(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "one")
	first, _ := keptNight(t, root, 7, 31, 14)
	saved := mailNightMaxPasses
	mailNightMaxPasses = 5
	defer func() { mailNightMaxPasses = saved }()
	mailNightAfterFolder = func(pass int, folder, sub string) {
		if folder == "" && sub == "tmp" {
			nightMessage(t, box, fmt.Sprintf("cur/1%d.imported:2,S", pass), "x")
		}
	}
	made := makeNight(t, 7, 31)
	if made.Code != transport.MailNightCodeMailboxBusy || made.Class != transport.MailNightClassPrerequisite {
		t.Fatalf("made = %+v", made)
	}
	if got, _ := os.ReadDir(filepath.Dir(first)); len(got) != 1 {
		t.Fatalf("a failed copy left something: %v", got)
	}
}

func TestMailNightInterruptedRunLeavesTheFormerNightWhole(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "one")
	first, _ := keptNight(t, root, 7, 31, 14)
	before := nightFiles(t, first)
	// Killed after it was made and before it got its name; and killed halfway.
	made := makeNight(t, 7, 31)
	dir := filepath.Dir(first)
	half := filepath.Join(dir, mailNightWorkPrefix+"000009-20261223T023000Z-night", "mail", "cur")
	if err := os.MkdirAll(half, 0o700); err != nil {
		t.Fatal(err)
	}
	nights, err := openMailNights(false)
	if err != nil {
		t.Fatal(err)
	}
	copies, unfinished, err := nights.copies("d7/m31")
	nights.close()
	if err != nil || len(copies) != 1 || len(unfinished) != 2 {
		t.Fatalf("copies %v unfinished %v err %v", copies, unfinished, err)
	}
	if got := nightFiles(t, first); !slices.Equal(got, before) {
		t.Fatalf("the former night changed: %v", got)
	}
	// Half a copy never gets a name, even when it is asked for.
	if kept := finishNight(t, 7, 31, "000009-20261223T023000Z-night", true, 14); kept.Kept || kept.Code != transport.MailNightCodeFailed {
		t.Fatalf("kept = %+v", kept)
	}
	second, held := keptNight(t, root, 7, 31, 14)
	if held.Copies != 2 || filepath.Base(second)[:6] != made.Token[:6] {
		t.Fatalf("held = %+v, %s after %s", held, second, made.Token)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 2 {
		t.Fatalf("leftovers: %v", entries)
	}
}

func TestMailNightClockSetBackKeepsTheOrder(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "one")
	at := time.Date(2026, 12, 23, 2, 30, 0, 0, time.UTC)
	mailNightClock = func() time.Time { return at }
	for range 3 {
		keptNight(t, root, 7, 31, 3)
		at = at.AddDate(0, 0, 1)
	}
	at = at.AddDate(0, -2, 0)
	newest, held := keptNight(t, root, 7, 31, 3)
	if held.Copies != 3 || !strings.HasPrefix(filepath.Base(newest), "000004-202610") {
		t.Fatalf("held = %+v newest %s", held, newest)
	}
	if _, err := os.Stat(newest); err != nil {
		t.Fatalf("the newest copy was taken for the oldest: %v", err)
	}
}

func TestMailNightOfAMailboxMadeAgainStartsAnew(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "old owner's")
	old, _ := keptNight(t, root, 7, 31, 14)
	// Deleted and made again under the same address while a copy was made:
	// the Panel finds another account and throws the copy away.
	made := makeNight(t, 7, 31)
	if dropped := finishNight(t, 7, 31, made.Token, false, 14); dropped.Kept || dropped.Code != "" {
		t.Fatalf("dropped = %+v", dropped)
	}
	if err := os.RemoveAll(box); err != nil {
		t.Fatal(err)
	}
	again, held := keptNight(t, root, 7, 32, 14)
	if held.Copies != 1 || filepath.Dir(again) == filepath.Dir(old) || len(nightFiles(t, filepath.Join(again, "mail"))) != 0 {
		t.Fatalf("held = %+v %s", held, again)
	}
	// The folder of a mailbox that has copies is gone: no empty night.
	if made := makeNight(t, 7, 31); made.Code != transport.MailNightCodeFolderMissing {
		t.Fatalf("made = %+v", made)
	}
}

func TestMailNightDiskFloor(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "one")
	at := time.Date(2026, 12, 1, 2, 30, 0, 0, time.UTC)
	mailNightClock = func() time.Time { return at }
	for range 5 {
		keptNight(t, root, 7, 31, 14)
		at = at.AddDate(0, 0, 1)
		keptNight(t, root, 8, 40, 14)
	}
	count := func(dir string) int {
		entries, _ := os.ReadDir(filepath.Join(root, mailNightsFolder, dir))
		return len(entries)
	}
	// Three removals make room: the oldest of all go first.
	free := int64(transport.MailNightDiskFloorBytes) - 3
	mailNightFreeBytes = func(*os.File) (int64, error) { free++; return free - 1, nil }
	made := makeNight(t, 7, 31)
	if made.Code != "" || len(made.Evicted) != 2 {
		t.Fatalf("made = %+v", made)
	}
	finishNight(t, 7, 31, made.Token, false, 14)
	if a, b := count("d7/m31"), count("d8/m40"); a != 3 || b != 4 {
		t.Fatalf("left %d and %d", a, b)
	}
	// Never enough: the newest three of each stay, no new copy, a reason.
	mailNightFreeBytes = func(*os.File) (int64, error) { return 1 << 20, nil }
	made = makeNight(t, 7, 31)
	if made.Code != transport.MailNightCodeDiskLow || !transport.MailNightServerWide(made.Code) || made.Token != "" {
		t.Fatalf("made = %+v", made)
	}
	if a, b := count("d7/m31"), count("d8/m40"); a != 3 || b != 3 {
		t.Fatalf("left %d and %d", a, b)
	}
	if _, err := os.Stat(filepath.Join(box, "cur/1.a:2,S")); err != nil {
		t.Fatal("the mail itself was touched")
	}
}

func TestMailNightSaysOtherDiskAndNoHardLinks(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "one")
	n := &maildirNight{ctx: context.Background(), seen: map[[2]uint64]struct{}{}}
	n.uid, n.gid = mailNightOwner()
	from, err := unix.Open(filepath.Join(box, "cur"), unix.O_RDONLY|unix.O_DIRECTORY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(from)
	if f := mailNightFailureOf(n.linkFailure(unix.EXDEV, from, from, "", "1.a:2,S")); f.code != transport.MailNightCodeOtherDisk {
		t.Fatalf("EXDEV: %+v", f)
	}
	saved := mailNightLinksWork
	defer func() { mailNightLinksWork = saved }()
	if !saved(from) {
		t.Fatal("this file system has hard links")
	}
	if entries, _ := os.ReadDir(filepath.Join(box, "cur")); len(entries) != 1 {
		t.Fatalf("the probe left something: %v", entries)
	}
	mailNightLinksWork = func(int) bool { return false }
	f := mailNightFailureOf(n.linkFailure(unix.EPERM, from, from, "", "1.a:2,S"))
	if f.code != transport.MailNightCodeNoHardLinks || !transport.MailNightServerWide(f.code) {
		t.Fatalf("EPERM: %+v", f)
	}
	_ = root
}

func TestMailNightSizeCountsOnlyWhatTheMailboxNoLongerHas(t *testing.T) {
	root, box := configureNightTest(t)
	big := strings.Repeat("x", 1<<20)
	nightMessage(t, box, "cur/1.big:2,S", big)
	nightMessage(t, box, "cur/2.big:2,S", big)
	_, held := keptNight(t, root, 7, 31, 14)
	if held.Bytes >= 1<<20 {
		t.Fatalf("messages still in the mailbox were counted: %d", held.Bytes)
	}
	if err := os.Remove(filepath.Join(box, "cur/2.big:2,S")); err != nil {
		t.Fatal(err)
	}
	keptNight(t, root, 7, 31, 14)
	_, held = keptNight(t, root, 7, 31, 14)
	if held.Bytes < 1<<20 || held.Bytes >= 2<<20 {
		t.Fatalf("one deleted message of 1 MB: %d", held.Bytes)
	}
}

func TestHeldMailNightsAreListedOnlyWithoutAnOwnerAndRemovedExactly(t *testing.T) {
	root, box := configureNightTest(t)
	backupBaseDir = filepath.Join(t.TempDir(), "backups")
	nightMessage(t, box, "cur/1.a:2,S", "one")
	keptNight(t, root, 7, 31, 14)
	keptNight(t, root, 7, 32, 14)
	keptNight(t, root, 7, 32, 14)
	keptNight(t, root, 9, 50, 14)
	keptNight(t, root, 9, 51, 14)
	var resp transport.DeletionHoldingInventoryResponse
	list := func(req transport.DeletionHoldingInventoryRequest) []string {
		resp = transport.DeletionHoldingInventoryResponse{}
		if err := (&Agent{}).DeletionHoldingInventoryV1(&req, &resp); err != nil || resp.MailNightsError != "" {
			t.Fatalf("%v %+v", err, resp)
		}
		out := []string{}
		for _, item := range resp.Items {
			out = append(out, fmt.Sprintf("%s %d %d %d", item.Kind, item.DomainID, item.AccountID, item.Files))
		}
		slices.Sort(out)
		return out
	}
	if got := list(transport.DeletionHoldingInventoryRequest{}); len(got) != 0 {
		t.Fatalf("not asked for, but listed: %v", got)
	}
	got := list(transport.DeletionHoldingInventoryRequest{MailNights: true, LiveDomainIDs: []int{7}, LiveAccountIDs: []int{31}})
	if !slices.Equal(got, []string{"mail_nights 7 32 2", "mail_nights 9 0 2"}) {
		t.Fatalf("items = %v", got)
	}
	// The other lists of the mail root do not take the copies for mail
	// somebody left.
	if left, more, err := leftMailFolders(root); err != nil || more {
		t.Fatal(err)
	} else {
		for _, one := range left {
			if strings.Contains(one.Path, mailNightsFolder) {
				t.Fatalf("listed as left mail: %+v", one)
			}
		}
	}
	for _, bad := range []transport.RemoveHeldItemRequest{{Kind: transport.HeldItemMailNights}, {Kind: transport.HeldItemMailNights, DomainID: 7, AccountID: -1},
		{Kind: transport.HeldItemMailNights, DomainID: 7, Name: "../x"}} {
		if resp := removeHeld(t, bad); resp.Removed || resp.Error == "" {
			t.Fatalf("%+v: %+v", bad, resp)
		}
	}
	for range 2 {
		if resp := removeHeld(t, transport.RemoveHeldItemRequest{Kind: transport.HeldItemMailNights, DomainID: 7, AccountID: 32}); !resp.Removed {
			t.Fatalf("%+v", resp)
		}
	}
	if resp := removeHeld(t, transport.RemoveHeldItemRequest{Kind: transport.HeldItemMailNights, DomainID: 9}); !resp.Removed || resp.Absent {
		t.Fatalf("%+v", resp)
	}
	entries, _ := os.ReadDir(filepath.Join(root, mailNightsFolder))
	if len(entries) != 1 || entries[0].Name() != "d7" {
		t.Fatalf("left: %v", entries)
	}
	if _, err := os.Stat(filepath.Join(root, mailNightsFolder, "d7/m31")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(box, "cur/1.a:2,S")); err != nil {
		t.Fatal("the mailbox was touched")
	}
}

func TestMailNightWebmailFailureKeepsTheMail(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "one")
	webmailMailboxExport = func(context.Context, string) ([]byte, []byte, error) { return nil, nil, errors.New("locked") }
	made := makeNight(t, 7, 31)
	if made.Code != "" || made.Webmail != transport.MailNightWebmailFailed || made.Messages != 1 {
		t.Fatalf("made = %+v", made)
	}
	webmailMailboxExport = func(context.Context, string) ([]byte, []byte, error) { return []byte("card"), []byte("{}"), nil }
	copied, _ := keptNight(t, root, 7, 31, 14)
	if got := nightFiles(t, filepath.Join(copied, "webmail")); !slices.Equal(got, []string{"contacts.vcf", "webmail.json"}) {
		t.Fatalf("webmail = %v", got)
	}
}

func TestMailNightRefusesAWrongRequest(t *testing.T) {
	configureNightTest(t)
	for _, change := range []func(*transport.MailNightMakeRequest){
		func(r *transport.MailNightMakeRequest) { r.DomainID = 0 },
		func(r *transport.MailNightMakeRequest) { r.AccountID = -1 },
		func(r *transport.MailNightMakeRequest) { r.Kind = "other" },
		func(r *transport.MailNightMakeRequest) { r.Account.Address = "../../etc@example.test" },
	} {
		req := nightRequest(7, 31, transport.MailNightKindNight)
		change(req)
		var resp transport.MailNightMakeResponse
		if err := (&Agent{}).MailNightMakeV1(req, &resp); err != nil || resp.Code != transport.MailNightCodeInvalid {
			t.Fatalf("%+v: %v %+v", req, err, resp)
		}
	}
	for _, token := range []string{"", "../x", "000001-20261223T023000Z-night/..", "000001-20261223T023000Z-night\n"} {
		if resp := finishNight(t, 7, 31, token, true, 14); resp.Code != transport.MailNightCodeInvalid {
			t.Fatalf("%q: %+v", token, resp)
		}
	}
}
