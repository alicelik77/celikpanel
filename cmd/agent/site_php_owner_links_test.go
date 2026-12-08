package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// alpha.157 eleventh fix round (the lab's third run, 4 Dec 2026): the owner's
// links to a site's own PHP service after `systemctl disable` removed the
// folder it emptied, and a record that stays while a link is missing. Seams
// only: no real unit folder is touched.

// disableAsSystemd plays `systemctl disable unit`: every link to the unit is
// removed (unitLinks.disable), and each .wants or .requires folder that is
// empty then is removed with it, as systemd removes a folder it emptied.
func disableAsSystemd(t *testing.T, links unitLinks, unit string) {
	t.Helper()
	links.disable(t, unit)
	folders, _ := filepath.Glob(filepath.Join(links.dir, "*"))
	for _, folder := range folders {
		if !strings.HasSuffix(folder, ".wants") && !strings.HasSuffix(folder, ".requires") {
			continue
		}
		info, err := os.Lstat(folder)
		if err != nil || !info.IsDir() {
			continue
		}
		if entries, err := os.ReadDir(folder); err == nil && len(entries) == 0 {
			if err := os.Remove(folder); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// ownerLinksRecordedAndDisabled makes the owner's links to site 12's unit in
// `folders` (each folder holding only that link), records them as the lock
// does before its disable, plays the disable and the enable, and returns the
// unit folder and the unit's own file.
func ownerLinksRecordedAndDisabled(t *testing.T, folders ...string) (string, string, unitLinks) {
	t.Helper()
	_, links, _ := ownerLinksHost(t)
	dir := links.dir
	own := filepath.Join(dir, "celikphp-12.service")
	for _, folder := range folders {
		placeLink(t, dir, folder, "celikphp-12.service", own)
	}
	if note := perSitePHPRememberOwnerLinks(12, "8.4"); note != "" {
		t.Fatalf("record: %q", note)
	}
	disableAsSystemd(t, links, "celikphp-12.service")
	for _, folder := range folders {
		if _, err := os.Lstat(filepath.Join(dir, folder)); !os.IsNotExist(err) {
			t.Fatalf("the fake disable left the emptied folder %s", folder)
		}
	}
	links.enable(t, "celikphp-12.service")
	return dir, own, links
}

func recordThere(t *testing.T) bool {
	t.Helper()
	_, err := os.Lstat(perSitePHPOwnerLinksPath(12))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return err == nil
}

// A recorded link whose folder `systemctl disable` removed (the folder held
// only that link: the commonest case, the lab's nginx.service.wants) is put
// back with its folder, made 0755 under the Agent's umask (0027); the answer
// is that a link was made (the caller's one daemon-reload follows), no note,
// and the record is removed. Without the change the folder counted as gone,
// nothing was made, the answer named the add-wants command and the record was
// removed all the same.
func TestAnOwnerLinkWhoseFolderSystemdRemovedIsPutBackWithItsFolder(t *testing.T) {
	old := syscall.Umask(0o027)
	defer syscall.Umask(old)
	dir, own, _ := ownerLinksRecordedAndDisabled(t, "nginx.service.wants", "backup.target.requires")
	made, note := perSitePHPPutBackOwnerLinks(12)
	if !made || note != "" {
		t.Fatalf("put back: made %v, note %q", made, note)
	}
	for _, folder := range []string{"nginx.service.wants", "backup.target.requires"} {
		info, err := os.Lstat(filepath.Join(dir, folder))
		if err != nil || !info.IsDir() || info.Mode().Perm() != 0o755 {
			t.Fatalf("the folder %s: %v %v", folder, info, err)
		}
		if !linkTo(filepath.Join(dir, folder, "celikphp-12.service"), own) {
			t.Fatalf("the owner's link in %s is not back", folder)
		}
	}
	if recordThere(t) {
		t.Fatal("the record stays although every link is back")
	}
}

// A path at the recorded folder's name that is not a real folder (a link to
// a folder elsewhere, a regular file) is never used or replaced: nothing is
// made through it or in its place, the answer names the command the owner
// runs and that the record is kept, and the record stays. Without the change
// the record was removed while the link was not back.
func TestAnOwnerLinkThatCannotBePutBackKeepsItsRecord(t *testing.T) {
	for _, obstacle := range []string{"link", "file"} {
		t.Run(obstacle, func(t *testing.T) {
			dir, _, _ := ownerLinksRecordedAndDisabled(t, "nginx.service.wants")
			path := filepath.Join(dir, "nginx.service.wants")
			elsewhere := t.TempDir()
			if obstacle == "link" {
				if err := os.Symlink(elsewhere, path); err != nil {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(path, []byte("the owner's file\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			made, note := perSitePHPPutBackOwnerLinks(12)
			if made || !strings.Contains(note, "sudo systemctl add-wants 'nginx.service' celikphp-12.service") ||
				!strings.Contains(note, "the record is kept and CelikPanel tries again the next time it enables this service") {
				t.Fatalf("put back: made %v, note %q", made, note)
			}
			if entries, _ := os.ReadDir(elsewhere); len(entries) != 0 {
				t.Fatal("a link was made through a folder that is a symbolic link")
			}
			info, err := os.Lstat(path)
			if err != nil || (obstacle == "link") != (info.Mode()&os.ModeSymlink != 0) || (obstacle == "file") != info.Mode().IsRegular() {
				t.Fatalf("the obstacle was replaced: %v %v", info, err)
			}
			if !recordThere(t) {
				t.Fatal("the record was removed while a link is not back")
			}
		})
	}
}

// One recorded link back, one missed: the record stays with both; once the
// obstacle is gone the next put-back (the next enable) makes the missing
// one, leaves the one already back as it is, and removes the record. A
// disable in between merges into the kept record without losing or
// doubling a folder. Without the change the record was gone after the first
// put-back and the second made nothing.
func TestAKeptOwnerLinkRecordIsFinishedByTheNextEnable(t *testing.T) {
	dir, own, links := ownerLinksRecordedAndDisabled(t, "nginx.service.wants", "custom.target.wants")
	blocked := filepath.Join(dir, "custom.target.wants")
	if err := os.WriteFile(blocked, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if made, note := perSitePHPPutBackOwnerLinks(12); !made || !strings.Contains(note, "add-wants 'custom.target'") || strings.Contains(note, "'nginx.service'") {
		t.Fatalf("first put-back: made %v, note %q", made, note)
	}
	record, err := readPerSitePHPOwnerLinks(12)
	if err != nil || record == nil || strings.Join(record.Folders, " ") != "custom.target.wants nginx.service.wants" {
		t.Fatalf("the kept record %+v %v", record, err)
	}
	// A disable meanwhile (an Apply's undo, a lock) records again: merged.
	if note := perSitePHPRememberOwnerLinks(12, "8.4"); note != "" {
		t.Fatalf("second record: %q", note)
	}
	disableAsSystemd(t, links, "celikphp-12.service")
	links.enable(t, "celikphp-12.service")
	if record, err = readPerSitePHPOwnerLinks(12); err != nil || strings.Join(record.Folders, " ") != "custom.target.wants nginx.service.wants" {
		t.Fatalf("the merged record %+v %v", record, err)
	}
	if err := os.Remove(blocked); err != nil {
		t.Fatal(err)
	}
	if made, note := perSitePHPPutBackOwnerLinks(12); !made || note != "" {
		t.Fatalf("second put-back: made %v, note %q", made, note)
	}
	for _, folder := range []string{"nginx.service.wants", "custom.target.wants"} {
		if !linkTo(filepath.Join(dir, folder, "celikphp-12.service"), own) {
			t.Fatalf("the owner's link in %s is not back", folder)
		}
		if entries, _ := os.ReadDir(filepath.Join(dir, folder)); len(entries) != 1 {
			t.Fatalf("%s holds %d entries, want the one link", folder, len(entries))
		}
	}
	if recordThere(t) {
		t.Fatal("the record stays although every link is back")
	}
}
