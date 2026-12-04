package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/alicelik/celikpanel/internal/services"
)

// The links the server's owner made by hand to a site's own PHP service (R3a
// fifth fix round, SF-a, 3 Dec 2026): `systemctl add-wants custom.target
// celikphp-<id>.service` puts a link to the unit's file in
// /etc/systemd/system/custom.target.wants. `systemctl disable` removes EVERY
// link to the unit, the owner's too, and `enable` puts back only the links of
// the unit's own [Install] section. So before each disable of such a unit the
// Agent records the owner's links (a root-only record beside its record of
// the sandbox's files), and after each enable it puts back those that are
// absent (and the folder systemd removed when it emptied it) and removes the
// record once every link is back. Nothing leaves root's hands; no new
// systemctl verb is launched (a link is a file operation of the Agent's).
//
// What counts as the owner's link: in a real folder (not a link) of
// /etc/systemd/system whose name is a systemd unit name ending .wants or
// .requires, an entry named celikphp-<id>.service that is a symbolic link to
// the unit's own file (absolute, or relative to its folder), in a folder that
// is none of the unit's own [Install] folders (services.PerSitePHPInstallFolders)
// and none of a versioned shared PHP-FPM service's .wants folders (SF-1's rule:
// such a link in another version's folder is CelikPanel's own stale link,
// which Apply and a switch remove; an owner's own add-wants php<v>-fpm.service
// cannot be told apart from it and is not recorded).
//
// Sitenin kendi PHP hizmetine sunucu sahibinin elle eklediği bağlantılar,
// hizmet devre dışı bırakılmadan önce kaydedilir ve yeniden etkinleştirildikten
// sonra geri konur.

// perSitePHPOwnerLinkFolderRe is a folder whose links an owner can make with
// add-wants or add-requires: a unit name of systemd's characters (it starts
// with a letter, a digit or an escape), a type, then .wants or .requires.
// R3a sixth fix round (minor 3): systemd's own escapes \xNN count as one
// character (a mount unit's name escapes a dash in its path, as
// srv-my\x2ddata.mount for /srv/my-data); no other backslash, no quote, no
// space. Anything else is never recorded: a folder that does not match but
// holds a link to the unit is named instead (perSitePHPRememberOwnerLinks).
var perSitePHPOwnerLinkFolderRe = regexp.MustCompile(`^(?:[A-Za-z0-9]|\\x[0-9a-fA-F]{2})(?:[A-Za-z0-9:_.@-]|\\x[0-9a-fA-F]{2}){0,200}\.[a-z]{1,16}\.(wants|requires)$`)

// perSitePHPOwnerLinksMu serializes the records' read-modify-write.
var perSitePHPOwnerLinksMu sync.Mutex

// perSitePHPOwnerLinks is the record of one site's unit.
type perSitePHPOwnerLinks struct {
	Unit    string   `json:"unit"`
	Folders []string `json:"folders"`
}

// perSitePHPOwnerLinksPath is site siteID's record: root-only, beside the
// Agent's record of the sandbox's files
// (/var/lib/celikpanel-agent-private/sandbox/celikphp-<id>.owner-links.json).
func perSitePHPOwnerLinksPath(siteID int) string {
	return filepath.Join(filepath.Dir(sandboxLedgerPath), strings.TrimSuffix(services.PerSitePHPUnit(siteID), ".service")+".owner-links.json")
}

// perSitePHPLinkTarget is where the symbolic link at path points, cleaned
// (a relative target joined to the link's folder); "" when path is not a
// symbolic link.
func perSitePHPLinkTarget(path string) string {
	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		return ""
	}
	target, err := os.Readlink(path)
	if err != nil || target == "" {
		return ""
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(path), target)
	}
	return filepath.Clean(target)
}

// perSitePHPOwnerLinkFolders reads which folders hold an owner's link to site
// siteID's unit (the unit's own [Install] folders for `version` excluded):
// folders, recorded and put back; and unnamed (R3a sixth fix round, minor 3),
// the real folders whose name is not one the pattern admits but which hold a
// link to the unit: never recorded, only named. It reads only.
func perSitePHPOwnerLinkFolders(siteID int, version string) (folders, unnamed []string, err error) {
	unit := services.PerSitePHPUnit(siteID)
	unitFile := perSitePHPUnitFile(siteID)
	own := map[string]bool{}
	for _, folder := range services.PerSitePHPInstallFolders(version) {
		own[folder] = true
	}
	entries, err := os.ReadDir(perSitePHPUnitDir)
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || own[name] || perSitePHPSharedWantsRe.MatchString(name) {
			continue
		}
		if perSitePHPLinkTarget(filepath.Join(perSitePHPUnitDir, name, unit)) != unitFile {
			continue
		}
		if perSitePHPOwnerLinkFolderRe.MatchString(name) {
			folders = append(folders, name)
		} else {
			unnamed = append(unnamed, name)
		}
	}
	return folders, unnamed, nil
}

// readPerSitePHPOwnerLinks reads site siteID's record (nil when there is
// none). A record that cannot be read is an error, never "none".
func readPerSitePHPOwnerLinks(siteID int) (*perSitePHPOwnerLinks, error) {
	path := perSitePHPOwnerLinksPath(siteID)
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	var record perSitePHPOwnerLinks
	if err == nil {
		err = json.Unmarshal(raw, &record)
	}
	if err == nil && record.Unit != services.PerSitePHPUnit(siteID) {
		err = fmt.Errorf("it names %q", record.Unit)
	}
	if err != nil {
		return nil, fmt.Errorf("the record %s could not be read: %v", path, err)
	}
	return &record, nil
}

// perSitePHPOwnerLinkCommand is the command the server's owner runs to make
// the link in `folder` again (the target taken from the validated folder
// name only). R3a sixth fix round (minor 3): the target is single-quoted, so
// the shell passes an escape such as \x2d to systemctl as it is (the pattern
// admits no quote).
func perSitePHPOwnerLinkCommand(siteID int, folder string) string {
	unit := services.PerSitePHPUnit(siteID)
	if target, ok := strings.CutSuffix(folder, ".requires"); ok {
		return "sudo systemctl add-requires '" + target + "' " + unit
	}
	return "sudo systemctl add-wants '" + strings.TrimSuffix(folder, ".wants") + "' " + unit
}

func perSitePHPOwnerLinkCommands(siteID int, folders []string) string {
	commands := make([]string, 0, len(folders))
	for _, folder := range folders {
		commands = append(commands, perSitePHPOwnerLinkCommand(siteID, folder))
	}
	return strings.Join(commands, " ; ")
}

// perSitePHPRememberOwnerLinks is the step before a disable of site siteID's
// unit (whose [Install] section names PHP `version`): the owner's links are
// added to the record (merged: a scan that finds none, as after an earlier
// disable, never empties it); the record is written atomically, 0600, in the
// Agent's root-only folder. It returns "" or, when the links could not be
// read or recorded, the sentence that names them with the commands the
// server's owner runs once the service is enabled again (also in the
// journal); the disable goes ahead either way.
func perSitePHPRememberOwnerLinks(siteID int, version string) string {
	name := strings.TrimSuffix(services.PerSitePHPUnit(siteID), ".service")
	found, unnamed, err := perSitePHPOwnerLinkFolders(siteID, version)
	if err != nil {
		note := fmt.Sprintf("the links the server owner may have added to %s by hand could not be read before it was disabled (%v), so any such link is not put back when it is enabled again; systemctl add-wants makes one again", name, err)
		log.Printf("site %d: %s", siteID, note)
		return note
	}
	// R3a sixth fix round (minor 3): links in folders the pattern does not
	// admit are named, never recorded.
	unnamedNote := perSitePHPUnnamedOwnerLinks(siteID, name, unnamed)
	perSitePHPOwnerLinksMu.Lock()
	defer perSitePHPOwnerLinksMu.Unlock()
	record, err := readPerSitePHPOwnerLinks(siteID)
	if err == nil {
		if record == nil {
			record = &perSitePHPOwnerLinks{Unit: services.PerSitePHPUnit(siteID)}
		}
		before := len(record.Folders)
		record.Folders = mergePerSitePHPFolders(record.Folders, found)
		if len(record.Folders) == before {
			return unnamedNote
		}
		var raw []byte
		if raw, err = json.MarshalIndent(record, "", "  "); err == nil {
			err = writePrivateFile(perSitePHPOwnerLinksPath(siteID), raw)
		}
	}
	if err != nil {
		note := fmt.Sprintf("the links the server owner added to %s by hand could not be recorded before it was disabled (%v); once it is enabled again the server owner runs %s", name, err, perSitePHPOwnerLinkCommands(siteID, found))
		log.Printf("site %d: %s", siteID, note)
		return joinNotes(unnamedNote, note)
	}
	log.Printf("site %d: recorded the links the server owner added to %s by hand (%s) in %s before it is disabled; they are put back when it is enabled again", siteID, name, strings.Join(found, ", "), perSitePHPOwnerLinksPath(siteID))
	return unnamedNote
}

// perSitePHPUnnamedOwnerLinks names (answer and journal) the links to site
// siteID's unit in folders whose name the pattern does not admit (R3a sixth
// fix round, minor 3): the disable removes them and nothing puts them back,
// so the server's owner is told which, quoted as read, to make them again.
func perSitePHPUnnamedOwnerLinks(siteID int, name string, unnamed []string) string {
	if len(unnamed) == 0 {
		return ""
	}
	quoted := make([]string, 0, len(unnamed))
	for _, folder := range unnamed {
		quoted = append(quoted, fmt.Sprintf("%q", folder))
	}
	note := fmt.Sprintf("links to %s in folders of %s whose names CelikPanel does not read as a unit's (%s) were not recorded before it was disabled, so they are not put back when it is enabled again; the server owner makes each again by hand then", name, perSitePHPUnitDir, strings.Join(quoted, ", "))
	log.Printf("site %d: %s", siteID, note)
	return note
}

func mergePerSitePHPFolders(have, found []string) []string {
	seen := map[string]bool{}
	merged := []string{}
	for _, folder := range append(append([]string{}, have...), found...) {
		if !seen[folder] {
			seen[folder] = true
			merged = append(merged, folder)
		}
	}
	sort.Strings(merged)
	return merged
}

// perSitePHPPutBackOwnerLinks is the step after an enable of site siteID's
// unit: each recorded link that is absent is made again (os.Symlink to the
// unit's own file), never through a link. It returns whether a link was made
// (the caller then runs one daemon-reload, or reuses the one its path runs
// next) and "" or the sentence naming each link that could not be put back
// with the command the server's owner runs (also in the journal). A record
// that cannot be read is kept and named.
//
// alpha.157 eleventh fix round (the lab's third run, 4 Dec 2026):
// `systemctl disable` removes a .wants or .requires folder it emptied, so the
// commonest case, a folder that held only this link, came back as "folder
// gone" and the link was never put back. A recorded folder that is missing
// is made again, as `systemctl add-wants`/`add-requires` makes it: one
// os.Mkdir (never MkdirAll) directly in the unit folder, which must itself be
// a real folder, for a name the pattern admits, mode 0755 whatever the
// Agent's umask. A path there that is not a real folder (a link, a file), or
// something else at the link's name, is never used or replaced: that link is
// missed. The record is removed only when every link it names is back; with
// one missed it stays (a later record merges into it) and the next enable of
// this service (an Apply, a version switch, another unlock) tries again.
func perSitePHPPutBackOwnerLinks(siteID int) (bool, string) {
	name := strings.TrimSuffix(services.PerSitePHPUnit(siteID), ".service")
	perSitePHPOwnerLinksMu.Lock()
	defer perSitePHPOwnerLinksMu.Unlock()
	record, err := readPerSitePHPOwnerLinks(siteID)
	if err != nil {
		note := fmt.Sprintf("the links the server owner added to %s by hand were not put back: %v; it is left as it is", name, err)
		log.Printf("site %d: %s", siteID, note)
		return false, note
	}
	if record == nil {
		return false, ""
	}
	unit := services.PerSitePHPUnit(siteID)
	unitFile := perSitePHPUnitFile(siteID)
	made := false
	var missed, back []string
	for _, folder := range record.Folders {
		if !perSitePHPOwnerLinkFolderRe.MatchString(folder) {
			log.Printf("site %d: the record of its owner's links names %q, which is no unit folder; it is not used", siteID, folder)
			continue
		}
		dir := filepath.Join(perSitePHPUnitDir, folder)
		link := filepath.Join(dir, unit)
		madeFolder := false
		info, err := os.Lstat(dir)
		if errors.Is(err, os.ErrNotExist) {
			// systemd removed the folder it emptied at the disable: it is made
			// again directly in the unit folder, only while that is a real
			// folder (never a link), as add-wants makes it: root's, 0755.
			unitDir, dirErr := os.Lstat(perSitePHPUnitDir)
			if dirErr != nil || !unitDir.IsDir() {
				missed = append(missed, folder)
				continue
			}
			if err := os.Mkdir(dir, 0o755); err != nil {
				missed = append(missed, folder)
				continue
			}
			madeFolder = true
			if err := os.Chmod(dir, 0o755); err != nil {
				_ = os.Remove(dir)
				missed = append(missed, folder)
				continue
			}
		} else if err != nil || !info.IsDir() {
			missed = append(missed, folder)
			continue
		}
		if perSitePHPLinkTarget(link) == unitFile {
			continue
		}
		if _, err := os.Lstat(link); err == nil {
			// Something else is at that name now: it is the owner's, left.
			missed = append(missed, folder)
			continue
		}
		if err := os.Symlink(unitFile, link); err != nil {
			if madeFolder {
				_ = os.Remove(dir)
			}
			missed = append(missed, folder)
			continue
		}
		made = true
		back = append(back, folder)
	}
	if len(back) > 0 {
		log.Printf("site %d: put back the links the server owner had added to %s by hand: %s", siteID, name, strings.Join(back, ", "))
	}
	if len(missed) == 0 {
		if err := os.Remove(perSitePHPOwnerLinksPath(siteID)); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("site %d: the record of its owner's links could not be removed: %v", siteID, err)
		}
		return made, ""
	}
	// alpha.157 eleventh fix round: the record stays while a link is missing.
	note := fmt.Sprintf("links the server owner had added to %s by hand could not be put back after it was enabled again (their folder is not a real folder or could not be made, or holds something else at that name); the server owner runs %s; the record is kept and CelikPanel tries again the next time it enables this service", name, perSitePHPOwnerLinkCommands(siteID, missed))
	log.Printf("site %d: %s", siteID, note)
	return made, note
}

// forgetPerSitePHPOwnerLinks removes site siteID's record (the site's
// deletion: its unit is gone, so are the links' meaning).
func forgetPerSitePHPOwnerLinks(siteID int) {
	perSitePHPOwnerLinksMu.Lock()
	defer perSitePHPOwnerLinksMu.Unlock()
	if err := os.Remove(perSitePHPOwnerLinksPath(siteID)); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("site %d: the record of its owner's links could not be removed: %v", siteID, err)
	}
}
