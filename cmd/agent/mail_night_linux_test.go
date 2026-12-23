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
	clear(mailBackFacts.known) // the copies of two tests can have one name
	configureMailMutationTest(t)
	withLifecycleTestBuild(t)
	root = mailRootDir
	box = filepath.Join(root, "example.test", "info")
	savedHas, savedFree, savedClock, savedSwept, savedExport := mailStoreHasDovecot, mailNightFreeBytes, mailNightClock, mailNightSwept, webmailMailboxExport
	mailStoreHasDovecot = func() bool { return true }
	mailNightFreeBytes = func(*os.File) (int64, error) { return 100 << 30, nil }
	savedFiles := mailNightFileNumbers
	mailNightFileNumbers = func(*os.File) (uint64, uint64, error) { return 0, 0, nil }
	mailNightSwept = time.Time{}
	webmailMailboxExport = func(context.Context, string) ([]byte, []byte, error) { return nil, nil, nil }
	t.Cleanup(func() {
		mailStoreHasDovecot, mailNightFreeBytes, mailNightClock, mailNightSwept, webmailMailboxExport = savedHas, savedFree, savedClock, savedSwept, savedExport
		mailNightFileNumbers = savedFiles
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

func thinNights(t *testing.T, domainID, accountID int) transport.MailNightThinResponse {
	t.Helper()
	var resp transport.MailNightThinResponse
	if err := (&Agent{}).MailNightThinV1(&transport.MailNightThinRequest{ExpectedBuildCommit: buildCommit, DomainID: domainID, Mailbox: transport.MailBackMailbox{AccountID: accountID, Address: nightTestAddress}}, &resp); err != nil {
		t.Fatal(err)
	}
	return resp
}

// A Panel database that went back to an earlier state gives a number a second
// time: the second person's mailbox gets no copy among the first person's,
// and theirs stay as they are.
func TestMailNightRefusesANumberThatWasAnotherMailboxs(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "first person's")
	first, _ := keptNight(t, root, 7, 31, 14)
	before := nightFiles(t, first)
	nightMessage(t, filepath.Join(root, "example.test", "other"), "cur/9.b:2,S", "second person's")
	req := nightRequest(7, 31, transport.MailNightKindNight)
	req.Account.Address = "other@example.test"
	var made transport.MailNightMakeResponse
	if err := (&Agent{}).MailNightMakeV1(req, &made); err != nil {
		t.Fatal(err)
	}
	if made.Code != transport.MailNightCodeOtherMailbox || made.Class != transport.MailNightClassPrerequisite || made.Token != "" ||
		!strings.Contains(made.Detail, mailNightsFolder+"/d7/m31") || strings.Contains(made.Detail, "@") {
		t.Fatalf("made = %+v", made)
	}
	entries, _ := os.ReadDir(filepath.Dir(first))
	if len(entries) != 1 || !slices.Equal(nightFiles(t, first), before) {
		t.Fatalf("the first person's copies changed: %v", entries)
	}
	// A copy whose record cannot be read proves nothing either.
	if err := os.WriteFile(filepath.Join(first, mailNightAccountFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if made := makeNight(t, 7, 31); made.Code != transport.MailNightCodeOtherMailbox {
		t.Fatalf("made = %+v", made)
	}
}

// The disk fills up between two nights: old copies go without a new one, and
// file numbers count like bytes.
func TestMailNightFloorIsKeptWithoutACopyAndCountsFileNumbers(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "one")
	for range 6 {
		keptNight(t, root, 7, 31, 14)
	}
	floor := func() transport.MailNightFloorResponse {
		var resp transport.MailNightFloorResponse
		if err := (&Agent{}).MailNightFloorV1(&transport.MailNightFloorRequest{ExpectedBuildCommit: buildCommit}, &resp); err != nil {
			t.Fatal(err)
		}
		return resp
	}
	left := func() int {
		entries, _ := os.ReadDir(filepath.Join(root, mailNightsFolder, "d7/m31"))
		return len(entries)
	}
	// btrfs names no number: that is no shortage.
	if resp := floor(); resp.Code != "" || len(resp.Evicted) != 0 || left() != 6 {
		t.Fatalf("with room: %+v, %d copies", resp, left())
	}
	numbers := uint64(4)
	mailNightFileNumbers = func(*os.File) (uint64, uint64, error) { numbers++; return 100, numbers - 1, nil }
	if resp := floor(); resp.Code != "" || len(resp.Evicted) != 1 || left() != 5 {
		t.Fatalf("one copy too many: %+v, %d copies", resp, left())
	}
	mailNightFileNumbers = func(*os.File) (uint64, uint64, error) { return 2_600_000, 100_000, nil }
	resp := floor()
	if resp.Code != transport.MailNightCodeFilesLow || !transport.MailNightServerWide(resp.Code) || left() != transport.MailNightNewestKept {
		t.Fatalf("few file numbers: %+v, %d copies", resp, left())
	}
	if made := makeNight(t, 7, 31); made.Code != transport.MailNightCodeFilesLow {
		t.Fatalf("made = %+v", made)
	}
	// A very large disk is not asked for a twentieth of a very large number.
	mailNightFileNumbers = func(*os.File) (uint64, uint64, error) { return 1 << 32, transport.MailNightFilesFloorMost, nil }
	if resp := floor(); resp.Code != "" {
		t.Fatalf("a large disk: %+v", resp)
	}
}

// Mail deleted to save a full disk stays held by the newest three copies;
// the administrator's button leaves only the newest.
func TestMailNightThinLeavesOnlyTheNewestCopy(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.big:2,S", strings.Repeat("x", 8<<20))
	for range 5 {
		keptNight(t, root, 7, 31, 14)
	}
	if err := os.Remove(filepath.Join(box, "cur/1.big:2,S")); err != nil {
		t.Fatal(err)
	}
	keptNight(t, root, 7, 32, 14)
	newest, held := keptNight(t, root, 7, 31, 14)
	if held.Bytes < 8<<20 {
		t.Fatalf("the deleted message is held: %d", held.Bytes)
	}
	resp := thinNights(t, 7, 31)
	if resp.Code != "" || resp.Removed != 5 || resp.Copies != 1 || resp.Bytes < 0 || resp.Bytes >= 8<<20 {
		t.Fatalf("thin = %+v", resp)
	}
	if _, err := os.Stat(filepath.Join(newest, mailNightManifestFile)); err != nil {
		t.Fatal(err)
	}
	for range 2 { // one copy: nothing to delete, also when pressed again
		if resp := thinNights(t, 7, 32); resp.Code != "" || resp.Removed != 0 || resp.Copies != 1 {
			t.Fatalf("thin = %+v", resp)
		}
	}
	if resp := thinNights(t, 0, 31); resp.Code != transport.MailNightCodeInvalid {
		t.Fatalf("thin = %+v", resp)
	}
}

func TestMailNightCapsTheFoldersOfAMailbox(t *testing.T) {
	root, box := configureNightTest(t)
	saved := mailNightMaxFolders
	mailNightMaxFolders = 20
	defer func() { mailNightMaxFolders = saved }()
	add := func(from, to int) {
		for i := from; i < to; i++ {
			if err := os.MkdirAll(filepath.Join(box, fmt.Sprintf(".F%d", i), "cur"), 0o700); err != nil {
				t.Fatal(err)
			}
		}
	}
	add(0, 18) // with the inbox and Sent: exactly the most
	keptNight(t, root, 7, 31, 14)
	add(18, 19)
	made := makeNight(t, 7, 31)
	if made.Code != transport.MailNightCodeTooManyDirs || made.Class != transport.MailNightClassFailed || made.Token != "" {
		t.Fatalf("made = %+v", made)
	}
	entries, _ := os.ReadDir(filepath.Join(root, mailNightsFolder, "d7/m31"))
	if len(entries) != 1 {
		t.Fatalf("left: %v", entries)
	}
}

// A message copied thousands of times inside one mailbox uses up the names a
// file may have: it is really copied once, and the mailbox still gets its
// copy. What goes beyond the limit is left out and counted.
func TestMailNightReallyCopiesAMessageWithoutAFreeName(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/0.a:2,S", "many names")
	// ext4 allows 65,000 names for one file, this test 120.
	const names, most = 50, 120
	savedLink := mailNightLinkMessage
	defer func() { mailNightLinkMessage = savedLink }()
	mailNightLinkMessage = func(from int, name string, into int) error {
		var stat unix.Stat_t
		if err := unix.Fstatat(from, name, &stat, unix.AT_SYMLINK_NOFOLLOW); err == nil && stat.Nlink >= most {
			return unix.EMLINK
		}
		return savedLink(from, name, into)
	}
	for i := 1; i < names; i++ {
		if err := os.Link(filepath.Join(box, "cur/0.a:2,S"), filepath.Join(box, fmt.Sprintf("cur/%d.a:2,S", i))); err != nil {
			t.Fatal(err)
		}
	}
	keptNight(t, root, 7, 31, 14)
	made := makeNight(t, 7, 31)
	if made.Code != "" || made.Messages != names || made.LeftOut != 0 {
		t.Fatalf("made = %+v", made)
	}
	finishNight(t, 7, 31, made.Token, true, 14)
	files := map[uint64]int{}
	cur := filepath.Join(root, mailNightsFolder, "d7/m31", made.Token, "mail/cur")
	for _, name := range nightFiles(t, cur) {
		var stat unix.Stat_t
		if err := unix.Lstat(filepath.Join(cur, name), &stat); err != nil || stat.Size != int64(len("many names")) {
			t.Fatalf("%s: %v %d", name, err, stat.Size)
		}
		files[stat.Ino]++
	}
	if len(files) != 2 {
		t.Fatalf("%d files for one message, want the mailbox's and one copy", len(files))
	}
	saved := mailNightCopiedLimit
	mailNightCopiedLimit = 5
	defer func() { mailNightCopiedLimit = saved }()
	made = makeNight(t, 7, 31)
	if made.Code != "" || made.LeftOut == 0 || made.Messages+made.LeftOut != names {
		t.Fatalf("beyond the limit: %+v", made)
	}
	finishNight(t, 7, 31, made.Token, false, 14)
}

// Measuring never holds an answer up: a size that is not ready is not known,
// and the list has it at a later look.
func TestMailNightSizesHoldNothingUp(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "one")
	saved := mailNightMeasureTime
	mailNightMeasureTime = 0
	_, held := keptNight(t, root, 7, 31, 14)
	mailNightMeasureTime = saved
	if held.Copies != 1 || held.Bytes != -1 {
		t.Fatalf("held = %+v", held)
	}
	savedWait := heldMailNightListWait
	defer func() { heldMailNightListWait = savedWait }()
	heldMailNightSizes.turn.Lock() // the measuring is held up
	heldMailNightListWait = 20 * time.Millisecond
	items, err := heldMailNights([]int{7}, nil)
	heldMailNightSizes.turn.Unlock()
	if err != nil || len(items) != 1 || !items[0].Unknown {
		t.Fatalf("items = %+v %v", items, err)
	}
	heldMailNightListWait = 10 * time.Second
	if items, err = heldMailNights([]int{7}, nil); err != nil || len(items) != 1 || items[0].Unknown || items[0].Bytes == 0 {
		t.Fatalf("items = %+v %v", items, err)
	}
}

func TestHeldMailNightsAskedForDuringACopyAreBusyNotFailed(t *testing.T) {
	root, box := configureNightTest(t)
	nightMessage(t, box, "cur/1.a:2,S", "one")
	keptNight(t, root, 7, 31, 14)
	mailNightMu.Lock()
	resp := removeHeld(t, transport.RemoveHeldItemRequest{Kind: transport.HeldItemMailNights, DomainID: 7, AccountID: 31})
	mailNightMu.Unlock()
	if !resp.Busy || resp.Removed {
		t.Fatalf("during a copy: %+v", resp)
	}
	if resp := removeHeld(t, transport.RemoveHeldItemRequest{Kind: transport.HeldItemMailNights, DomainID: 7, AccountID: 31}); resp.Busy || !resp.Removed {
		t.Fatalf("after it: %+v", resp)
	}
}
