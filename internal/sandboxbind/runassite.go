package sandboxbind

import (
	"errors"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// The run-as-site step (R4c3, 17 December 2026; docs/SITE-SANDBOX.md §2.3).
//
// The Agent starts some commands with a site's account itself, outside any
// unit: a database client that loads a file into the site's database, an
// application's install steps, mkdir/rm/mv in an app's folder, a service
// app's shell steps, a WordPress tool of a site in the earlier PHP form. Such
// a process used to run in the host's mount namespace. A site's PHP and its
// tasks run with the same account, ProtectProc=invisible shows them the
// processes of that account, and /proc/<pid>/mountinfo has no further check,
// so while the command lived the site's code read the server's whole mount
// table from it: every other site's bind below /run/celikpanel-sandbox, every
// file-access view below /var/www/celikpanel/access and every login's jail
// below /run/celikpanel-ftp, each named after a domain.
//
// The Agent therefore starts its own program under the helper's name with
// this step (cmd/agent/site_account_exec_linux.go), and the helper:
//
//  1. as root in the host's namespace, makes each of the three roots that
//     exists a mount point of its own, shared in a peer group of its own,
//     under the root's lock (EnsureRootMount, as every bind step does; the
//     views' root only when RootWanted says so, otherwise it stays the
//     owner's ordinary folder), so that a bind made below it later lands only
//     on copies of that mount and none on the parent's, and so has nothing to
//     land on in a namespace where the root is detached;
//  2. enters a mount namespace of its own on its one thread and makes every
//     mount in it a slave: the owner's later mounts and unmounts still reach
//     the command (a running import never keeps an unmounted disk busy),
//     and nothing it does reaches the host;
//  3. detaches the three roots, and anything still mounted at or below them,
//     in that namespace, and reads its own table again: if anything is left at
//     or below a root, nothing is run (fail closed, one plain line). A root
//     that becomes a mount point of its own only after the start (the views'
//     root when the first view comes, a root made then) reaches the namespace
//     as that mount alone: what is bound below it afterwards does not;
//  3a. (R4c6, 17 December 2026) builds there a scheduled task's view of the
//     same site, read from sitesandbox.TaskStepView (TaskDirectives, the one
//     source): each existing path of the one hidden list made inaccessible
//     the way systemd's InaccessiblePaths= does (what is mounted at or below
//     it detached, then a node of mode 0 bound read-only over it), the site
//     account's filtered /etc/passwd and /etc/group bound read-only (checked
//     beforehand: root's own regular files naming this account with its uid
//     and group; a missing one is a refusal, never the unfiltered file), /tmp
//     and /var/tmp an empty memory file system of their own, and /proc a new
//     instance with hidepid=invisible (kernel 5.8 or newer: an older kernel
//     would change the server's own /proc, so it refuses). Everything is read
//     back from the step's own table before the account changes; anything
//     that does not hold refuses. A site's PHP or task of the same account
//     that follows the command's /proc/<pid>/root or /proc/<pid>/cwd then
//     reaches only what its own task could;
//  4. drops to the site's account exactly as before (its uid, its primary
//     group, no supplementary groups, so no capability is left), arms the
//     parent-death signal again (the change of account clears it) and checks
//     that the Agent still lives;
//  5. enters the folder as the account and replaces itself with the command:
//     the same process, so the Agent's process group, its kill on cancel and
//     on the time limit, its input stream, its output and the exit status are
//     the command's own, as before.
//
// The words come as one argument vector, never through a shell: the six
// settings first, each exactly once and only in its "--name=value" form, then
// "--", then the command and its arguments as they are. A word after "--" is
// never read as a setting. The environment is the command's own: the helper
// passes on exactly what the Agent gave it.
//
// Çalıştırma adımı: Agent'ın bir sitenin hesabıyla başlattığı komut kendi bağlama
// ad alanında çalışır; üç kök orada boştur, başka sitenin klasörü görünmez.

// RunAsSiteCommand is the helper's word for the step.
const RunAsSiteCommand = "run-as-site"

// The exit statuses of the step's own failures (the convention of chroot and
// env): RunAsSiteRefused when nothing was run (a refusal, a namespace or a
// table that could not be made safe, the account or the folder), and
// RunAsSiteCannotRun or RunAsSiteNotFound when the command itself could not be
// started. Any other status is the command's own.
const (
	RunAsSiteRefused   = 125
	RunAsSiteCannotRun = 126
	RunAsSiteNotFound  = 127
)

// RunAsSiteRequest is one command to run as a site's account.
type RunAsSiteRequest struct {
	// UID and GID are the site's account and its primary group.
	UID, GID uint32
	// Account is the account's name: the step binds its filtered account
	// files (sitesandbox.AccountViewPasswd) and checks that they name it with
	// UID and GID (R4c6).
	Account string
	// Dir is the folder the command starts in, entered as the account.
	Dir string
	// Program is the absolute path the command is started from.
	Program string
	// Mark is the Agent's random word for this one start: the step's refusal
	// line carries it, so a line the command itself prints can never pass for
	// the step's (R4c6; RunAsSiteRefusalLine). The command never sees it: it
	// is the step's own argument, which exec replaces.
	Mark string
	// Argv is the command's argument vector; Argv[0] is its own name.
	Argv []string
}

const runAsSiteUsage = "usage: sandbox-helper run-as-site --uid=<site account> --gid=<its group> --account=<its name> --dir=<folder> --program=<absolute path> --mark=<32 hex digits> -- <name> [<argument> ...]"

// nobodyID and noID are never a site's account or group. NobodyAccount is the
// one account the step runs that is no site's: the MariaDB client of a domain
// without hosting of its own loads a restored file as it
// (cmd/agent's databaseLoadFallbackUser), in the same view.
const (
	nobodyID      = 65534
	noID          = 1<<32 - 1
	NobodyAccount = "nobody"
)

var runAsSiteAccountPattern = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)
var runAsSiteMarkPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// Validate refuses what can never be a site's command.
func (r RunAsSiteRequest) Validate() error {
	switch {
	case r.UID == nobodyID && r.Account == NobodyAccount:
	case r.UID < 1000 || r.UID == nobodyID || r.UID == noID:
		return errors.New("the account is not a site's account")
	}
	switch {
	case !runAsSiteAccountPattern.MatchString(r.Account) || r.Account == "root":
		return errors.New("the account's name is not a site account's")
	case !runAsSiteMarkPattern.MatchString(r.Mark):
		return errors.New("the mark is not 32 hexadecimal digits")
	case r.GID == 0 || r.GID == noID:
		return errors.New("the group is not a site's group")
	case !cleanAbsolute(r.Dir):
		return errors.New("the folder is not a clean absolute path")
	case !cleanAbsolute(r.Program):
		return errors.New("the program is not a clean absolute path")
	case len(r.Argv) == 0:
		return errors.New("the command is empty")
	}
	for _, word := range r.Argv {
		if strings.IndexByte(word, 0) >= 0 {
			return errors.New("a word of the command holds a NUL byte")
		}
	}
	return nil
}

func cleanAbsolute(p string) bool {
	return p != "" && strings.IndexByte(p, 0) < 0 && path.IsAbs(p) && path.Clean(p) == p
}

// RunAsSiteArgs are the helper's words for r, after the program's own name:
// the step, the four settings, "--", then the command as it is.
func RunAsSiteArgs(r RunAsSiteRequest) ([]string, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	args := []string{
		RunAsSiteCommand,
		"--uid=" + strconv.FormatUint(uint64(r.UID), 10),
		"--gid=" + strconv.FormatUint(uint64(r.GID), 10),
		"--account=" + r.Account,
		"--dir=" + r.Dir,
		"--program=" + r.Program,
		"--mark=" + r.Mark,
		"--",
	}
	return append(args, r.Argv...), nil
}

// RunAsSiteRefusalPrefix begins the one line the step writes when it runs
// nothing (exit status RunAsSiteRefused), as the Agent shows it.
const RunAsSiteRefusalPrefix = "celikpanel-sandbox: nothing was run as the site's account: "

// runAsSiteMarkedPrefix is the prefix as the step writes it, with the start's
// mark.
func runAsSiteMarkedPrefix(mark string) string {
	return "celikpanel-sandbox [" + mark + "]: nothing was run as the site's account: "
}

// RunAsSiteRefusalLine finds the step's own refusal line in output, the one
// that carries mark, and gives it back without the mark; ok is false when
// there is none (a line the command printed has no mark it could know).
func RunAsSiteRefusalLine(output, mark string) (line string, ok bool) {
	if !runAsSiteMarkPattern.MatchString(mark) {
		return "", false
	}
	prefix := runAsSiteMarkedPrefix(mark)
	for _, l := range strings.Split(output, "\n") {
		if rest, found := strings.CutPrefix(strings.TrimSpace(l), prefix); found {
			return RunAsSiteRefusalPrefix + rest, true
		}
	}
	return "", false
}

// ParseRunAsSite reads the words after the step's name strictly: each setting
// exactly once, only as --name=value, a number written as it is formatted,
// then "--" and at least one word.
func ParseRunAsSite(args []string) (RunAsSiteRequest, error) {
	var r RunAsSiteRequest
	seen := map[string]bool{}
	for i, word := range args {
		if word == "--" {
			r.Argv = append([]string{}, args[i+1:]...)
			for _, name := range []string{"uid", "gid", "account", "dir", "program", "mark"} {
				if !seen[name] {
					return RunAsSiteRequest{}, errors.New("--" + name + " is missing")
				}
			}
			return r, r.Validate()
		}
		name, value, ok := strings.Cut(strings.TrimPrefix(word, "--"), "=")
		if !strings.HasPrefix(word, "--") || !ok || seen[name] {
			return RunAsSiteRequest{}, errors.New("unexpected word " + strconv.Quote(word))
		}
		seen[name] = true
		switch name {
		case "uid", "gid":
			n, err := strconv.ParseUint(value, 10, 32)
			if err != nil || strconv.FormatUint(n, 10) != value {
				return RunAsSiteRequest{}, errors.New("--" + name + " is not a number")
			}
			if name == "uid" {
				r.UID = uint32(n)
			} else {
				r.GID = uint32(n)
			}
		case "account":
			r.Account = value
		case "dir":
			r.Dir = value
		case "program":
			r.Program = value
		case "mark":
			r.Mark = value
		default:
			return RunAsSiteRequest{}, errors.New("unknown setting " + strconv.Quote(word))
		}
	}
	return RunAsSiteRequest{}, errors.New(`"--" and the command are missing`)
}

// MountsAtOrBelow are the lines of table whose mount point is one of roots or
// lies below one of them.
func MountsAtOrBelow(table []MountLine, roots []string) []MountLine {
	var out []MountLine
	for _, m := range table {
		for _, root := range roots {
			if m.MountPoint == root || below(m.MountPoint, root) {
				out = append(out, m)
				break
			}
		}
	}
	return out
}
