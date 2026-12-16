package main

// The private mail maps (R4b, 16 December 2026; design addendum §6.2).
//
// Three of Postfix's maps list every customer's addresses: vmailbox (every
// mailbox and its folder), virtual (every forwarding address and its targets)
// and vmailbox_domains (every mail domain). Until R4b they were written 0644,
// so any account of the server, a site's PHP or task among them, could read
// them. Now they and their index (.db or .lmdb) are root:postfix 0640.
//
// Who reads them, as whom:
//   - Postfix's own processes. smtpd (recipient checks), cleanup
//     (virtual_alias_maps), trivial-rewrite (virtual_mailbox_domains) run as
//     the account postfix with the group postfix; virtual (delivery) runs as
//     root. Each opens its tables at its start, before it enters its chroot
//     and gives up root, and a process that sees a table changed ends and is
//     started again, so it opens the new file the same way. The group postfix
//     can read 0640 either way, also if a build opened a table later.
//   - postmap (root, through the Agent) builds the index.
//   - the Agent itself (root): the mailbox and forwarding screens, the
//     autoresponder, deletion and suspension read them.
//   - nothing else: Dovecot signs in from /etc/dovecot/users and delivers
//     nothing from these maps; webmail and the database tool do not read them.
//
// They are written root:postfix 0640 from the first byte (writeMailMutationFile)
// and every postmap leaves source and index so (postmapReadableContext). Where
// the server has no group postfix (no Postfix), root's own group is used: no
// one else reads them then. The Agent's start corrects existing files
// (correctPrivateMailMapModesAtStartup), so a server updated from an earlier
// release gets this without a button. Going back (D-025): an earlier release
// keeps an existing file's mode at its next write and its postmap makes source
// and index 0644 again; Postfix reads both forms.

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/user"
	"strconv"
)

// privateMailMapMode is the mode of the three maps and their index.
const privateMailMapMode os.FileMode = 0o640

// privateMailMap reports whether path is one of the three maps.
func privateMailMap(path string) bool {
	return path == postfixVBoxPath || path == postfixVirtualPath || path == postfixDomainsPath
}

// privateMailMapPaths are the three maps.
func privateMailMapPaths() []string {
	return []string{postfixVBoxPath, postfixVirtualPath, postfixDomainsPath}
}

// postfixMapGroupID is the group Postfix's processes run with (a seam for the
// tests): the group postfix, or false where it does not exist.
var postfixMapGroupID = func() (int, bool) {
	g, err := user.LookupGroup("postfix")
	if err != nil {
		return 0, false
	}
	gid, err := strconv.Atoi(g.Gid)
	if err != nil || gid < 0 {
		return 0, false
	}
	return gid, true
}

// privateMailMapGID is the group the three maps are given: postfix, or root's
// own group (0) where there is no Postfix.
func privateMailMapGID() int {
	if gid, ok := postfixMapGroupID(); ok {
		return gid
	}
	return 0
}

// privateMailMapOwner is the owner the three maps are given: root and
// privateMailMapGID. A seam: the component tests that do not run as root
// (CI) cannot give a file to root and set it to nil, so only the mode is set
// and checked there.
var privateMailMapOwner = func() *secureConfigOwner {
	return &secureConfigOwner{uid: 0, gid: uint32(privateMailMapGID())}
}

// writeMailMutationFile is mailMutationWrite: the three maps are published
// root:postfix 0640 from their first byte, every other mail file as before
// (an existing file's mode kept).
func writeMailMutationFile(path string, content []byte, mode os.FileMode) error {
	if privateMailMap(path) {
		return secureWriteConfigExactMode(path, content, privateMailMapMode, privateMailMapOwner())
	}
	return secureWriteConfig(path, content, mode)
}

// readableMailMapMetadata sets a map file (a source or its index) after a
// postmap: the three private maps root:postfix 0640, any other map 0644 as
// before.
func readableMailMapMetadata(source, file string) error {
	if privateMailMap(source) {
		owner := privateMailMapOwner()
		if owner == nil {
			return secureChmodMailFile(file, privateMailMapMode)
		}
		return secureSetMailFileMetadata(file, privateMailMapMode, int(owner.uid), int(owner.gid))
	}
	return secureChmodMailFile(file, 0o644)
}

// correctPrivateMailMapModesAtStartup runs once at each start of the Agent:
// an existing map or index that is not root:<group> 0640 becomes so. Only
// the owner, group and mode change, never the content; nothing is rebuilt and
// Postfix is not reloaded (it reads the same files). A file that cannot be
// corrected is logged; the next write of that map corrects it too.
func correctPrivateMailMapModesAtStartup() {
	gid := privateMailMapGID()
	corrected, err := correctPrivateMailMapModes(gid)
	if err != nil {
		log.Printf("mail maps: %d corrected to root:%d 0640; not all could be: %v", corrected, gid, err)
		return
	}
	if corrected > 0 {
		log.Printf("mail maps: %d corrected to root:%d 0640 (other accounts no longer read the addresses)", corrected, gid)
	}
}

func correctPrivateMailMapModes(gid int) (int, error) {
	corrected := 0
	var errs []error
	for _, source := range privateMailMapPaths() {
		for _, file := range []string{source, source + ".db", source + ".lmdb"} {
			_, mode, uid, fileGID, err := secureSnapshotMailFile(file)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", file, err))
				continue
			}
			if uid == 0 && fileGID == gid && mode.Perm() == privateMailMapMode && mode&^os.ModePerm == 0 {
				continue
			}
			if err := secureSetMailFileMetadata(file, privateMailMapMode, 0, gid); err != nil {
				errs = append(errs, err)
				continue
			}
			corrected++
		}
	}
	return corrected, errors.Join(errs...)
}
