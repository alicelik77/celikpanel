//go:build linux

package sandboxbind

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// readNoPanic reads one message from raw and turns a panic into a failure.
func readNoPanic(t *testing.T, name string, raw []byte) (m dbusMessage, err error) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			t.Errorf("%s: the reader panicked: %v", name, p)
			err = fmt.Errorf("panic")
		}
	}()
	return readDBusMessage(bufio.NewReader(bytes.NewReader(raw)))
}

// accepted is what the step takes as systemd's yes: a return to its call.
func accepted(m dbusMessage, err error) bool {
	return err == nil && m.kind == dbusMethodReturn && m.replySerial == 1
}

// (R4c10, the R4c9 re-read's N5) A malformed answer is refused, never a panic:
// one cut short at every length, header and body lengths that do not fit, a
// signature field that ends at the header's end or runs past it, any byte
// changed.
func TestStepScopeReaderRefusesMalformedAnswers(t *testing.T) {
	valid := testDBusAnswer(dbusMethodReturn, "", 1, "x")
	if m, err := readNoPanic(t, "valid", valid); !accepted(m, err) {
		t.Fatalf("the valid answer: %+v %v", m, err)
	}
	for n := 0; n < len(valid); n++ {
		if _, err := readNoPanic(t, "cut", valid[:n]); err == nil {
			t.Errorf("an answer cut at %d of %d bytes was read", n, len(valid))
		}
	}
	fields := binary.LittleEndian.Uint32(valid[12:])
	body := binary.LittleEndian.Uint32(valid[4:])
	for _, tc := range []struct {
		at    int
		value uint32
	}{
		{12, 0}, {12, 1}, {12, 7}, {12, fields - 1}, {12, fields - 8}, {12, fields + 8}, {12, 1 << 16}, {12, 1<<16 + 1}, {12, 0xffffffff},
		{4, body + 1}, {4, 1<<20 + 1}, {4, 0xffffffff},
	} {
		raw := append([]byte{}, valid...)
		binary.LittleEndian.PutUint32(raw[tc.at:], tc.value)
		if m, err := readNoPanic(t, "length", raw); accepted(m, err) {
			t.Errorf("a length %d at %d was taken: %+v", tc.value, tc.at, m)
		}
	}
	// Lengths that still frame the same fields (one more byte of padding in
	// the header, a body we do not read cut by one): read, never a panic.
	for _, tc := range []struct {
		at    int
		value uint32
	}{{12, fields + 1}, {4, body - 1}} {
		raw := append([]byte{}, valid...)
		binary.LittleEndian.PutUint32(raw[tc.at:], tc.value)
		readNoPanic(t, "framed", raw)
	}
	// A "g" field whose length byte lies at the header's end, or whose
	// length runs past it (the R4c9 re-read's case).
	gField := func(fieldsLen uint32, n byte) []byte {
		var h dbusWriter
		h.b = append(h.b, 'l', dbusMethodReturn, 1, 1)
		h.u32(0)
		h.u32(7)
		h.u32(fieldsLen)
		h.b = append(h.b, 5)
		h.sig("u")
		h.u32(1)
		h.b = append(h.b, 8)
		h.sig("g")
		h.b = append(h.b, n)
		h.align(8)
		return h.b
	}
	for _, tc := range []struct {
		fieldsLen uint32
		n         byte
	}{{12, 200}, {13, 200}, {16, 255}, {13, 1}} {
		if m, err := readNoPanic(t, "g", gField(tc.fieldsLen, tc.n)); err == nil || accepted(m, err) {
			t.Errorf("a signature field %d long in a header of %d: %+v %v", tc.n, tc.fieldsLen, m, err)
		}
	}
	// Any byte changed: never a panic.
	for i := range valid {
		for _, b := range []byte{0, 1, 0x7f, 0xff} {
			raw := append([]byte{}, valid...)
			raw[i] = b
			readNoPanic(t, "byte", raw)
		}
	}
}

// fakeSystemd serves one connection on a socket of its own as systemd's
// private socket does: the sign-in, the call, then what answer writes.
func fakeSystemd(t *testing.T, answer func(c net.Conn)) {
	t.Helper()
	oldSocket, oldWait := systemdPrivateSocket, stepScopeWait
	t.Cleanup(func() { systemdPrivateSocket, stepScopeWait = oldSocket, oldWait })
	systemdPrivateSocket = filepath.Join(t.TempDir(), "s")
	stepScopeWait = 2 * time.Second
	l, err := net.Listen("unix", systemdPrivateSocket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := bufio.NewReader(c)
		if line, err := r.ReadString('\n'); err != nil || !strings.HasPrefix(line, "\x00AUTH EXTERNAL ") {
			return
		}
		_, _ = c.Write([]byte("OK 0123456789abcdef0123456789abcdef\r\n"))
		if line, err := r.ReadString('\n'); err != nil || line != "BEGIN\r\n" {
			return
		}
		if m, err := readDBusMessage(r); err != nil || m.kind != dbusMethodCall {
			return
		}
		answer(c)
	}()
}

// (R4c10, the R4c9 re-read's N3) The step's reader on a socket: signals
// before the reply and a reply split over many reads are taken; an error
// reply, a reply to another call, an answer too large and no answer at all
// are refusals.
func TestStepScopeReaderOnASocket(t *testing.T) {
	req := RunAsSiteRequest{Scope: testScope, Slice: StepFixedSlice}
	for name, tc := range map[string]struct {
		answer func(c net.Conn)
		says   string
	}{
		"signals, then a reply in pieces": {func(c net.Conn) {
			for i := 0; i < 3; i++ {
				_, _ = c.Write(testDBusSignal(4096))
			}
			reply := testDBusAnswer(dbusMethodReturn, "", 1, "")
			for len(reply) > 0 {
				n := min(7, len(reply))
				_, _ = c.Write(reply[:n])
				reply = reply[n:]
				time.Sleep(2 * time.Millisecond)
			}
			time.Sleep(time.Second)
		}, ""},
		"a large signal, then the reply": {func(c net.Conn) {
			_, _ = c.Write(testDBusSignal(900 << 10))
			_, _ = c.Write(testDBusAnswer(dbusMethodReturn, "", 1, ""))
			time.Sleep(time.Second)
		}, ""},
		"an error reply": {func(c net.Conn) {
			_, _ = c.Write(testDBusAnswer(dbusError, "org.freedesktop.DBus.Error.InvalidArgs", 1, "Unknown property"))
			time.Sleep(time.Second)
		}, "systemd refused the scope " + testScope + ": org.freedesktop.DBus.Error.InvalidArgs: Unknown property"},
		"a reply to another call, then the end": {func(c net.Conn) {
			_, _ = c.Write(testDBusAnswer(dbusMethodReturn, "", 2, ""))
		}, "systemd's answer: EOF"},
		"an answer too large": {func(c net.Conn) {
			_, _ = c.Write(testDBusSignal(2 << 20))
			time.Sleep(time.Second)
		}, "an answer too large"},
		"no answer": {func(c net.Conn) {
			time.Sleep(3 * time.Second)
		}, "i/o timeout"},
	} {
		t.Run(strings.ReplaceAll(name, " ", "_"), func(t *testing.T) {
			fakeSystemd(t, tc.answer)
			err := startStepScope(req, 4242)
			switch {
			case tc.says == "" && err != nil:
				t.Fatalf("refused: %v", err)
			case tc.says != "" && (err == nil || !strings.Contains(err.Error(), tc.says)):
				t.Fatalf("%v, want %q", err, tc.says)
			}
		})
	}
}
