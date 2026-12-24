package virusdoor

import (
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Accounts are read from a list with one system account's NAME on a line
// ("#" starts a comment), never a number: a number is given to a new account
// after the old one is deleted, and must not take the right with it. A name
// is turned into today's number with /etc/passwd at every question.
//
// Hesaplar numarayla değil adla yazılır: silinen hesabın numarası başka
// hesaba verilirse hak onunla geçmez.
type accountList struct {
	list   string
	passwd string

	mu     sync.Mutex
	seen   [2]os.FileInfo
	seenAt time.Time
	uids   map[uint32]bool
}

// allowed says whether the kernel's account number may pass now.
func (a *accountList) allowed(uid uint32) bool {
	if uid == 0 {
		// Root reaches the scanner without the door too; the panel's own
		// question whether the door answers comes from root.
		return true
	}
	return a.now()[uid]
}

// now are the numbers that may pass now; the map is never changed afterwards.
// A list or an account file that cannot be read lets nobody pass, and is read
// again at the next question.
func (a *accountList) now() map[uint32]bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	list, listErr := os.Stat(a.list)
	passwd, passwdErr := os.Stat(a.passwd)
	if listErr != nil || passwdErr != nil {
		a.uids, a.seen = nil, [2]os.FileInfo{}
		return nil
	}
	// A file written within the clock's step of its last read could look the
	// same, so a young reading is not kept.
	if a.uids == nil || !sameFile(a.seen[0], list) || !sameFile(a.seen[1], passwd) || a.seenAt.Sub(newest(list, passwd)) < time.Second {
		uids, err := readAccounts(a.list, a.passwd)
		if err != nil {
			uids = nil
		}
		a.uids, a.seen, a.seenAt = uids, [2]os.FileInfo{list, passwd}, time.Now()
	}
	return a.uids
}

func newest(a, b os.FileInfo) time.Time {
	if a.ModTime().After(b.ModTime()) {
		return a.ModTime()
	}
	return b.ModTime()
}

func sameFile(a, b os.FileInfo) bool {
	return a != nil && os.SameFile(a, b) && a.ModTime().Equal(b.ModTime()) && a.Size() == b.Size()
}

// readFile is replaced in tests by one that fails.
var readFile = os.ReadFile

func readAccounts(list, passwd string) (map[uint32]bool, error) {
	uids := map[uint32]bool{}
	names, err := readFile(list)
	if err != nil {
		return nil, err
	}
	accounts, err := readFile(passwd)
	if err != nil {
		return nil, err
	}
	wanted := map[string]bool{}
	for _, name := range AccountNames(string(names)) {
		wanted[name] = true
	}
	for _, line := range strings.Split(string(accounts), "\n") {
		fields := strings.Split(line, ":")
		if len(fields) < 4 || !wanted[fields[0]] {
			continue
		}
		// The first entry of a name counts, as it does for the system.
		delete(wanted, fields[0])
		if uid, err := strconv.ParseUint(fields[2], 10, 32); err == nil && uid != 0 {
			uids[uint32(uid)] = true
		}
	}
	return uids, nil
}

// AccountNames are the names of a list, in its order.
func AccountNames(list string) []string {
	var names []string
	for _, line := range strings.Split(list, "\n") {
		if name := AccountOnLine(line); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// AccountOnLine is the account one line of the list names, or "".
func AccountOnLine(line string) string {
	line, _, _ = strings.Cut(line, "#")
	return strings.TrimSpace(line)
}
