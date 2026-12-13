package fileaccess

import (
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
)

// The file access view (13 December 2026, docs/FILE-ACCESS-VIEW.md): a
// person who connects with SFTP, FTP or the command line sees the site's
// folder under its domain name, "/peptamino.net", never the site's number.
//
// Each account with access gets a root of its own outside the hosting tree's
// numbered folders:
//
//	/var/www/celikpanel/access                    root:root 0711
//	/var/www/celikpanel/access/<account>          root:<account's group> 0750 (the chroot)
//	/var/www/celikpanel/access/<account>/<domain> root:root 0000, the site's home bound on it
//	/var/www/celikpanel/access/<account>/<id>     a link to <domain>, only for an account that had access before
//
// A command-line account's jail is copied into its own root. The site's real
// home, its account's home in /etc/passwd and every other host path keep
// their numbers (internal/hostingpath is unchanged). The bind mount is a
// plain systemd unit running util-linux mount, so it works at boot with
// CelikPanel stopped or removed (D-022).
//
// Dosya erişimi görünümü: her hesap kendi köküne kapanır ve siteyi alan
// adıyla görür; numara görünmez. Sitenin gerçek klasörü değişmez.

const (
	// ViewUnitDir holds the units CelikPanel writes for the views.
	ViewUnitDir = "/etc/systemd/system"
	// viewUnitPrefix starts every view unit's name.
	viewUnitPrefix = "celikpanel-files-"
	// AccessReadmeName is the owner's note in the access folder.
	AccessReadmeName = "README"
	// maxDomainNameLength bounds a domain name used in a path.
	maxDomainNameLength = 253
)

// AccessRoot is the folder that holds every account's own root.
func AccessRoot() string {
	return path.Join(hostingpath.HostingBase(), "access")
}

// ViewRoot is an account's own root: its chroot for SFTP, FTP and SSH.
func ViewRoot(account string) string {
	return path.Join(AccessRoot(), account)
}

// ViewDir is the mount point named after the domain, inside the account's root.
func ViewDir(account, domain string) string {
	return path.Join(ViewRoot(account), domain)
}

// ViewUnitName is the systemd unit that binds the site's home for account.
func ViewUnitName(account string) string {
	return viewUnitPrefix + account + ".service"
}

// ViewUnitPath is that unit's file.
func ViewUnitPath(account string) string {
	return path.Join(ViewUnitDir, ViewUnitName(account))
}

// AccessReadmePath is the owner's note.
func AccessReadmePath() string {
	return path.Join(AccessRoot(), AccessReadmeName)
}

// ValidDomainName accepts only what the panel stores for a domain: lower-case
// letters, digits, "." and "-"; at least one dot; no leading or trailing dot
// or hyphen in a label; no empty label (so no ".."); labels of at most 63
// characters and at most 253 in all. Such a name never meets a number (the
// old link), a jail folder (bin, etc, ...) or the README, which have no dot.
func ValidDomainName(name string) bool {
	if len(name) < 3 || len(name) > maxDomainNameLength || !strings.Contains(name, ".") {
		return false
	}
	for _, label := range strings.Split(name, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, r := range label {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
	}
	return true
}

// ChrootFor is the root an account is closed into: its own root in the view
// layout, its subscription's sites folder in the layout of earlier releases.
func ChrootFor(e Entry) string {
	if e.View {
		return ViewRoot(e.Username)
	}
	return ChrootDir(e.SubscriptionID)
}

// StartDirFor is the folder an account starts in, as it sees it.
func StartDirFor(e Entry) string {
	if e.View {
		return "/" + e.Domain
	}
	return StartDir(e.DomainID)
}

// OldLinkName is the name of the link that keeps a saved "/<id>" working.
func OldLinkName(e Entry) string {
	return strconv.Itoa(e.DomainID)
}

// AsView is the entry in the view layout under domain. old: the account had
// access before, so the link that keeps its saved address is made.
func AsView(e Entry, domain string, old bool) (Entry, error) {
	if !ValidDomainName(domain) {
		return e, fmt.Errorf("the domain name %q cannot name a folder", domain)
	}
	e.View, e.Domain, e.Old = true, domain, old
	return e, e.Validate()
}

// validateView checks the view fields of an entry.
func (e Entry) validateView() error {
	switch {
	case !e.View && (e.Domain != "" || e.Old):
		return errors.New("a domain name or an old link without the view layout")
	case e.View && !ValidDomainName(e.Domain):
		return fmt.Errorf("the domain name %q cannot name a folder", e.Domain)
	}
	return nil
}

// RenderViewUnit is the unit that binds the site's home onto the account's
// mount point: util-linux mount, nothing of CelikPanel. Both flags are asked
// in the bind itself (util-linux applies them since 2.27) and set again by a
// remount, so they hold whichever way the system's mount takes them; the
// Agent reads both from the mount table before anything names the root.
// If the remount fails, the bind is taken off again: the mount point stays
// closed (mode 0000) rather than open without its flags.
func RenderViewUnit(e Entry, mountPath, umountPath string) (string, error) {
	if err := e.Validate(); err != nil {
		return "", err
	}
	if !e.View {
		return "", errors.New("the entry is not in the view layout")
	}
	for _, program := range []string{mountPath, umountPath} {
		if !strings.HasPrefix(program, "/") || strings.ContainsAny(program, " \t\n\r%\\\"'") {
			return "", fmt.Errorf("invalid program path %q", program)
		}
	}
	home := SiteHome(e.SubscriptionID, e.DomainID)
	point := ViewDir(e.Username, e.Domain)
	var b strings.Builder
	fmt.Fprintf(&b, "# Shows the site folder %s to the account %s as /%s\n", home, e.Username, e.Domain)
	b.WriteString("# for SFTP, FTP and the command line (docs/FILE-ACCESS-VIEW.md). Standard\n")
	b.WriteString("# systemd and util-linux: it works without CelikPanel. Taking it away:\n")
	fmt.Fprintf(&b, "# systemctl disable --now %s\n", ViewUnitName(e.Username))
	b.WriteString("[Unit]\n")
	fmt.Fprintf(&b, "Description=Site folder of %s for file access\n", e.Username)
	fmt.Fprintf(&b, "RequiresMountsFor=%s %s\n", home, ViewRoot(e.Username))
	b.WriteString("Before=ssh.service sshd.service vsftpd.service\n")
	b.WriteString("\n[Service]\nType=oneshot\nRemainAfterExit=yes\n")
	fmt.Fprintf(&b, "ExecStart=%s --bind -o nosuid,nodev %s %s\n", mountPath, home, point)
	fmt.Fprintf(&b, "ExecStart=%s -o remount,bind,nosuid,nodev %s\n", mountPath, point)
	fmt.Fprintf(&b, "ExecStop=%s %s\n", umountPath, point)
	fmt.Fprintf(&b, "ExecStopPost=-%s -q %s\n", umountPath, point)
	b.WriteString("\n[Install]\nWantedBy=multi-user.target\n")
	return Seal("file access view of "+e.Username, b.String()), nil
}

// RenderAccessReadme is the owner's note in the access folder, English then
// Turkish.
func RenderAccessReadme() string {
	return Seal("note on the file access views", `These folders are views of the sites' own folders, not copies.
Each one is where an account with file access (SFTP, FTP, the command line)
is closed in; the site's folder is bound onto the folder named after its
domain by the unit celikpanel-files-<account>.service.

Deleting inside these folders deletes the site's files. Leave this folder out
of your own backups of /var/www: the site folders themselves are under
/var/www/celikpanel/subscriptions, and a copy through these views would hold
every site twice.

Bu klasörler sitelerin kendi klasörlerinin görünümleridir, kopyaları değildir.
Dosya erişimi (SFTP, FTP, komut satırı) olan her hesap burada kendi klasörüne
kapanır; sitenin klasörü, alan adıyla adlandırılan klasörün üzerine
celikpanel-files-<hesap>.service birimiyle bağlanır.

Bu klasörlerin içinde silmek sitenin dosyalarını siler. Kendi /var/www
yedeklerinizde bu klasörü dışarıda bırakın: site klasörlerinin kendileri
/var/www/celikpanel/subscriptions altındadır; bu görünümler
üzerinden alınan bir kopya her siteyi iki kez tutar.
`)
}

// ---------------------------------------------------------------------------
// The mount table

// MountEntry is one line of /proc/self/mountinfo, the parts the view needs.
type MountEntry struct {
	MountPoint string
	// Options are the mount's own options (nosuid, nodev, ro, ...).
	Options []string
}

// ParseMountInfo reads /proc/self/mountinfo.
func ParseMountInfo(content string) []MountEntry {
	var out []MountEntry
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 6 {
			continue
		}
		out = append(out, MountEntry{MountPoint: unescapeMountPath(fields[4]), Options: strings.Split(fields[5], ",")})
	}
	return out
}

func unescapeMountPath(value string) string {
	replacer := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	return replacer.Replace(value)
}

// MountAt is the top mount on point (the last one listed), if any.
func MountAt(table []MountEntry, point string) (MountEntry, bool) {
	var found MountEntry
	ok := false
	for _, entry := range table {
		if entry.MountPoint == point {
			found, ok = entry, true
		}
	}
	return found, ok
}

// CheckViewMountFlags says what is wrong with the mount on point: missing,
// or without nosuid or nodev. The caller also compares the device and inode
// of the mount point with the site's home.
func CheckViewMountFlags(table []MountEntry, point string) error {
	entry, ok := MountAt(table, point)
	if !ok {
		return fmt.Errorf("nothing is mounted on %s", point)
	}
	for _, flag := range []string{"nosuid", "nodev"} {
		found := false
		for _, option := range entry.Options {
			if option == flag {
				found = true
			}
		}
		if !found {
			return fmt.Errorf("the mount on %s is not %s", point, flag)
		}
	}
	return nil
}
