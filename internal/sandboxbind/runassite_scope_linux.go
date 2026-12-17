//go:build linux

package sandboxbind

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// The step's scope (R4c8, 17 December 2026; runassite.go step 0').
//
// The step's process was the Agent's child in the Agent's own control group:
// no memory, CPU or process limit, no port rule, no address rule and no SMTP
// block. Anything that made the command run a customer's code (a "\e" line of
// a loaded file; on Debian, whose kernel lets an account's process attach to
// another of the same account, the site's own task taking over the client)
// had what no unit of the site has, and a program it left behind lived on in
// the Agent's group. Now the step, still root and before anything else, asks
// systemd for a transient scope with its own process in it:
//
//   - in the site's slice (sitesandbox.SliceName), so the site's MemoryMax=,
//     TasksMax= and CPUQuota= hold for the step and all it starts; or, for an
//     account without a site's slice (nobody, a domain without hosting, a
//     step before the site's slice exists), in the system slice with
//     StepFixedMemoryMax and StepFixedTasksMax of its own;
//   - IPAddressDeny=any: no IP network at all (127.0.0.1 included; a local
//     socket such as MariaDB's is not IP). No step needs one: the caller
//     table of the R4c8 hand-back;
//   - SocketBindDeny=any where systemd enforces it (its BPF framework), as a
//     task has it;
//   - CollectMode=inactive-or-failed, so a scope that ended is not kept.
//
// It talks to systemd itself, over systemd's own socket for root
// (/run/systemd/private, the one systemctl uses as root), so no message bus
// and no other program is needed; then it reads /proc/self/cgroup until it is
// exactly "0::/<slice>/<scope>". A site's slice must have its file, checked
// before systemd is asked (the same proof a task has: ConditionPathExists= on
// that file); the fixed scope reads back exactly its own limits. systemd
// applies a scope's cgroup settings, address and port programs included,
// before it moves the process in, so once the process is there they hold.
// Anything else is the step's own refusal: nothing runs.
//
// The Agent ends the scope when the command ended (it kills what is left in
// it) and, at its start, the scopes of steps an earlier Agent left
// (cmd/agent/site_account_scope_linux.go).
//
// Adımın kapsamı: adım, başka her şeyden önce kendini sitenin dilimindeki ya
// da sabit sınırlı kendi kapsamına koyar ve bunu kendi cgroup satırından okur.

// systemdPrivateSocket is systemd's own socket for root.
var systemdPrivateSocket = "/run/systemd/private"

// stepCgroupRoot is the unified hierarchy.
var stepCgroupRoot = "/sys/fs/cgroup"

// stepScopeWait bounds the wait for systemd's answer and for the process to
// be in the scope.
var stepScopeWait = 20 * time.Second

// joinStepScope asks for req's scope with this process in it and proves it.
func joinStepScope(req RunAsSiteRequest) error {
	// A site's slice without its file is never asked for: systemd would
	// make it, empty, without the site's limits.
	if err := checkStepSliceFile(req); err != nil {
		return err
	}
	if err := startStepScope(req, os.Getpid()); err != nil {
		return err
	}
	if err := waitInStepScope(req, "/proc/self/cgroup"); err != nil {
		return err
	}
	return checkStepScopeLimits(req)
}

// stepScopeCgroup is the scope's cgroup path below the hierarchy's root.
func stepScopeCgroup(req RunAsSiteRequest) string {
	return "/" + StepScopeSlice(req.Slice) + "/" + req.Scope
}

// waitInStepScope reads file (a process's cgroup list) until it is exactly
// the scope's line.
func waitInStepScope(req RunAsSiteRequest, file string) error {
	want := "0::" + stepScopeCgroup(req)
	deadline := time.Now().Add(stepScopeWait)
	last := ""
	for {
		raw, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("%s: %v", file, err)
		}
		last = strings.TrimSpace(string(raw))
		if last == want {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the process is in %q, not %q", last, want)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// checkStepScopeLimits proves the limits that hold for the scope: a site's
// slice must be the site's real one (its file is there; a slice whose file
// is gone is made by systemd without any limit), the fixed scope reads back
// exactly its own.
func checkStepScopeLimits(req RunAsSiteRequest) error {
	read := func(dir, name string) (string, error) {
		raw, err := os.ReadFile(filepath.Join(stepCgroupRoot, dir, name))
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(raw)), nil
	}
	if req.Slice == StepFixedSlice {
		dir := stepScopeCgroup(req)
		for name, want := range map[string]int64{"memory.max": StepFixedMemoryMax, "pids.max": StepFixedTasksMax} {
			got, err := read(dir, name)
			if err != nil || got != strconv.FormatInt(want, 10) {
				return fmt.Errorf("the scope's %s is %q, not %d (%v)", name, got, want, err)
			}
		}
		return nil
	}
	if err := checkStepSliceFile(req); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(stepCgroupRoot, req.Slice)); err != nil {
		return fmt.Errorf("%s: %v", req.Slice, err)
	}
	return nil
}

// checkStepSliceFile: a site's slice is the site's real one when its file is
// there, the proof a task has (its ConditionPathExists= on the slice file,
// sitecron), never a number. The slice is the server owner's native unit
// (D-022, D-031): his own drop-in may lift a limit, and a task of the site
// then runs without it too, so the step has no more than a task; only a
// slice systemd would make up empty because its file is gone is refused.
func checkStepSliceFile(req RunAsSiteRequest) error {
	if req.Slice == StepFixedSlice {
		return nil
	}
	file := filepath.Join(stepSliceUnitDir, req.Slice)
	info, err := os.Lstat(file)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("%s has no file %s (%v), so systemd would make it without the site's limits", req.Slice, file, err)
	}
	return nil
}

// stepSliceUnitDir holds a site's slice file (the Agent's unit folder of a
// system Agent; a task's ConditionPathExists= names the same file).
var stepSliceUnitDir = "/etc/systemd/system"

// setNoNewPrivs sets NoNewPrivileges for the process and reads it back.
func setNoNewPrivs() error {
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return err
	}
	got, err := unix.PrctlRetInt(unix.PR_GET_NO_NEW_PRIVS, 0, 0, 0, 0)
	if err != nil {
		return err
	}
	if got != 1 {
		return fmt.Errorf("it reads back %d", got)
	}
	return nil
}

// stepScopeProperty is one property of StartTransientUnit's a(sv).
type stepScopeProperty struct {
	Name, Signature string
	write           func(w *dbusWriter)
}

// stepScopeProperties are the scope's properties for req and pid.
func stepScopeProperties(req RunAsSiteRequest, pid int) []stepScopeProperty {
	str := func(name, value string) stepScopeProperty {
		return stepScopeProperty{Name: name, Signature: "s", write: func(w *dbusWriter) { w.str(value) }}
	}
	u64 := func(name string, value uint64) stepScopeProperty {
		return stepScopeProperty{Name: name, Signature: "t", write: func(w *dbusWriter) { w.u64(value) }}
	}
	props := []stepScopeProperty{
		str("Slice", StepScopeSlice(req.Slice)),
		str("Description", "CelikPanel step with a site's account"),
		str("CollectMode", "inactive-or-failed"),
		{Name: "PIDs", Signature: "au", write: func(w *dbusWriter) {
			w.array(4, func() { w.u32(uint32(pid)) })
		}},
		// 0.0.0.0/0 and ::/0: every IP address.
		{Name: "IPAddressDeny", Signature: "a(iayu)", write: func(w *dbusWriter) {
			w.array(8, func() {
				for _, family := range []struct {
					af   int32
					size int
				}{{unix.AF_INET, 4}, {unix.AF_INET6, 16}} {
					w.align(8)
					w.u32(uint32(family.af))
					w.array(1, func() { w.b = append(w.b, make([]byte, family.size)...) })
					w.u32(0)
				}
			})
		}},
	}
	if req.DenyPorts {
		// One item: any family, any protocol, every port ("any").
		props = append(props, stepScopeProperty{Name: "SocketBindDeny", Signature: "a(iiqq)", write: func(w *dbusWriter) {
			w.array(8, func() {
				w.align(8)
				w.u32(0)
				w.u32(0)
				w.u16(0)
				w.u16(0)
			})
		}})
	}
	if req.Slice == StepFixedSlice {
		props = append(props, u64("MemoryMax", StepFixedMemoryMax), u64("MemorySwapMax", 0), u64("TasksMax", StepFixedTasksMax))
	}
	return props
}

// startStepScope calls systemd's StartTransientUnit for req's scope with pid
// in it, over systemd's own socket, and waits for its answer (the job).
func startStepScope(req RunAsSiteRequest, pid int) error {
	if !StepScopePattern.MatchString(req.Scope) {
		return errors.New("not a step scope's name")
	}
	conn, err := net.DialTimeout("unix", systemdPrivateSocket, stepScopeWait)
	if err != nil {
		return fmt.Errorf("systemd's socket %s: %v", systemdPrivateSocket, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(stepScopeWait))
	reader := bufio.NewReader(conn)
	// SASL EXTERNAL with this process's uid (root), then the binary protocol.
	uid := strconv.Itoa(os.Getuid())
	if _, err := conn.Write([]byte("\x00AUTH EXTERNAL " + fmt.Sprintf("%x", uid) + "\r\n")); err != nil {
		return fmt.Errorf("systemd's socket: %v", err)
	}
	line, err := reader.ReadString('\n')
	if err != nil || !strings.HasPrefix(line, "OK ") {
		return fmt.Errorf("systemd did not accept the sign-in (%q %v)", strings.TrimSpace(line), err)
	}
	if _, err := conn.Write([]byte("BEGIN\r\n")); err != nil {
		return fmt.Errorf("systemd's socket: %v", err)
	}
	if _, err := conn.Write(stepScopeMessage(req, pid)); err != nil {
		return fmt.Errorf("systemd's socket: %v", err)
	}
	for {
		reply, err := readDBusMessage(reader)
		if err != nil {
			return fmt.Errorf("systemd's answer: %v", err)
		}
		if reply.replySerial != 1 {
			continue
		}
		switch reply.kind {
		case dbusMethodReturn:
			return nil
		case dbusError:
			return fmt.Errorf("systemd refused the scope %s: %s: %s", req.Scope, reply.errorName, reply.errorText)
		}
	}
}

// stepScopeMessage is the method call StartTransientUnit(name, "fail",
// properties, no auxiliary units), serial 1, little-endian.
func stepScopeMessage(req RunAsSiteRequest, pid int) []byte {
	var body dbusWriter
	body.str(req.Scope)
	body.str("fail")
	body.array(8, func() {
		for _, p := range stepScopeProperties(req, pid) {
			body.align(8)
			body.str(p.Name)
			body.sig(p.Signature)
			p.write(&body)
		}
	})
	body.array(8, func() {})
	var h dbusWriter
	h.b = append(h.b, 'l', dbusMethodCall, 0, 1)
	h.u32(uint32(len(body.b)))
	h.u32(1)
	field := func(code byte, sig, value string) {
		h.align(8)
		h.b = append(h.b, code)
		h.sig(sig)
		if sig == "g" {
			h.sig(value)
		} else {
			h.str(value)
		}
	}
	h.array(8, func() {
		field(1, "o", "/org/freedesktop/systemd1")
		field(2, "s", "org.freedesktop.systemd1.Manager")
		field(3, "s", "StartTransientUnit")
		field(6, "s", "org.freedesktop.systemd1")
		field(8, "g", "ssa(sv)a(sa(sv))")
	})
	h.align(8)
	return append(h.b, body.b...)
}

// D-Bus message types.
const (
	dbusMethodCall   = 1
	dbusMethodReturn = 2
	dbusError        = 3
)

// dbusWriter marshals D-Bus values (little-endian); alignment is counted
// from the start of b, which is the start of a header or of a body (both
// start on an 8-byte boundary of the message).
type dbusWriter struct{ b []byte }

func (w *dbusWriter) align(n int) {
	for len(w.b)%n != 0 {
		w.b = append(w.b, 0)
	}
}
func (w *dbusWriter) u16(v uint16) { w.align(2); w.b = binary.LittleEndian.AppendUint16(w.b, v) }
func (w *dbusWriter) u32(v uint32) { w.align(4); w.b = binary.LittleEndian.AppendUint32(w.b, v) }
func (w *dbusWriter) u64(v uint64) { w.align(8); w.b = binary.LittleEndian.AppendUint64(w.b, v) }
func (w *dbusWriter) str(s string) {
	w.u32(uint32(len(s)))
	w.b = append(append(w.b, s...), 0)
}
func (w *dbusWriter) sig(s string) { w.b = append(append(append(w.b, byte(len(s))), s...), 0) }

// array writes an array whose elements align to elem: its length (without
// the padding before the first element), then the elements.
func (w *dbusWriter) array(elem int, body func()) {
	w.align(4)
	at := len(w.b)
	w.u32(0)
	w.align(elem)
	start := len(w.b)
	body()
	binary.LittleEndian.PutUint32(w.b[at:], uint32(len(w.b)-start))
}

// dbusMessage is what the step reads of an answer.
type dbusMessage struct {
	kind                 byte
	replySerial          uint32
	errorName, errorText string
}

// readDBusMessage reads one whole message and the header fields the step
// needs (a little-endian sender: systemd on every supported system).
func readDBusMessage(r *bufio.Reader) (dbusMessage, error) {
	fixed := make([]byte, 16)
	if _, err := io.ReadFull(r, fixed); err != nil {
		return dbusMessage{}, err
	}
	if fixed[0] != 'l' {
		return dbusMessage{}, errors.New("not a little-endian message")
	}
	bodyLen := binary.LittleEndian.Uint32(fixed[4:])
	fieldsLen := binary.LittleEndian.Uint32(fixed[12:])
	if bodyLen > 1<<20 || fieldsLen > 1<<16 {
		return dbusMessage{}, errors.New("an answer too large")
	}
	headerEnd := 16 + int(fieldsLen)
	padded := (headerEnd + 7) &^ 7
	rest := make([]byte, padded-16+int(bodyLen))
	if _, err := io.ReadFull(r, rest); err != nil {
		return dbusMessage{}, err
	}
	msg := append(fixed, rest...)
	m := dbusMessage{kind: fixed[1]}
	signature := ""
	at := 16
	for at < headerEnd {
		at = (at + 7) &^ 7
		if at+2 > headerEnd {
			break
		}
		code := msg[at]
		sigLen := int(msg[at+1])
		if at+2+sigLen+1 > headerEnd {
			return m, errors.New("a header field cut short")
		}
		sig := string(msg[at+2 : at+2+sigLen])
		at += 2 + sigLen + 1
		switch sig {
		case "u":
			at = (at + 3) &^ 3
			if at+4 > headerEnd {
				return m, errors.New("a header field cut short")
			}
			if code == 5 {
				m.replySerial = binary.LittleEndian.Uint32(msg[at:])
			}
			at += 4
		case "s", "o":
			at = (at + 3) &^ 3
			if at+4 > headerEnd {
				return m, errors.New("a header field cut short")
			}
			n := int(binary.LittleEndian.Uint32(msg[at:]))
			if at+4+n+1 > headerEnd {
				return m, errors.New("a header field cut short")
			}
			if code == 4 {
				m.errorName = string(msg[at+4 : at+4+n])
			}
			at += 4 + n + 1
		case "g":
			if at+1 > headerEnd {
				return m, errors.New("a header field cut short")
			}
			n := int(msg[at])
			if at+1+n+1 > headerEnd {
				return m, errors.New("a header field cut short")
			}
			if code == 8 {
				signature = string(msg[at+1 : at+1+n])
			}
			at += 1 + n + 1
		default:
			return m, fmt.Errorf("a header field of type %q", sig)
		}
	}
	body := msg[padded:]
	if m.kind == dbusError && strings.HasPrefix(signature, "s") && len(body) >= 4 {
		n := int(binary.LittleEndian.Uint32(body))
		if 4+n <= len(body) {
			m.errorText = string(body[4 : 4+n])
		}
	}
	return m, nil
}
