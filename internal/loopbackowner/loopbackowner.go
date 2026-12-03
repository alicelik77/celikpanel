// Package loopbackowner says whose program listens where a TCP connection to
// 127.0.0.1:port lands, from the kernel's own socket tables (slice C2, first
// fix round, point 3).
//
// The database tools' local server (nginx, 127.0.0.1:8306) is reached by the
// panel's door and the Agent's own check. When nginx is stopped any account
// may listen on that port; before a request (and before the key) is sent
// there, the listener must be root's: nginx's master process opens its
// listening sockets as root, and the kernel names the uid that created a
// socket in the "uid" column of /proc/net/tcp and /proc/net/tcp6. Those
// files are 0444 and list every socket of the reader's network namespace
// whatever its owner; the panel's unit has no ProcSubset=, ProtectProc= or
// PrivateNetwork= setting that would hide them, on Ubuntu 24.04 and Debian 13
// alike.
//
// A connection to 127.0.0.1:port can land on a listener bound to 127.0.0.1,
// to 0.0.0.0, or (through IPv4-mapped addresses, when the socket is not
// IPV6_V6ONLY, which the table does not show) to ::, ::ffff:127.0.0.1 or
// ::ffff:0.0.0.0. Every such listener counts; one that is not root's is
// enough to refuse.
//
// Çekirdeğin soket tablolarından 127.0.0.1:port'a gelen bağlantıyı kimin
// programının dinlediğini söyler; root'un olmayan bir dinleyici varsa hiçbir
// şey gönderilmez.
package loopbackowner

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

// Verdict is who listens where a connection to 127.0.0.1:port lands.
type Verdict int

const (
	// Unknown: the kernel's table could not be read or understood.
	Unknown Verdict = iota
	// None: nothing listens there.
	None
	// Root: every listener there is root's.
	Root
	// Other: at least one listener there is not root's.
	Other
)

// Tables are the paths the host's verdict reads (variables for tests).
var (
	TCPTable  = "/proc/net/tcp"
	TCP6Table = "/proc/net/tcp6"
)

// Read is the host's verdict for 127.0.0.1:port. /proc/net/tcp6 missing
// means IPv6 is off (no IPv6 socket can exist); any other failure is
// Unknown.
func Read(port int) (Verdict, error) {
	tcp, err := os.ReadFile(TCPTable)
	if err != nil {
		return Unknown, err
	}
	tcp6, err := os.ReadFile(TCP6Table)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Unknown, err
	}
	uids, err := Listeners(string(tcp), string(tcp6), port)
	if err != nil {
		return Unknown, err
	}
	return Decide(uids), nil
}

// Decide is the verdict for the uids of the listeners found.
func Decide(uids []uint32) Verdict {
	if len(uids) == 0 {
		return None
	}
	for _, uid := range uids {
		if uid != 0 {
			return Other
		}
	}
	return Root
}

// Listeners reads the two tables' text and answers the uids of the sockets
// in the listening state (0A) that a connection to 127.0.0.1:port can land
// on. A row it cannot read is an error: the answer is then not known.
func Listeners(tcp, tcp6 string, port int) ([]uint32, error) {
	var uids []uint32
	for _, table := range []struct {
		text string
		v6   bool
	}{{tcp, false}, {tcp6, true}} {
		for _, line := range strings.Split(table.text, "\n") {
			fields := strings.Fields(line)
			if len(fields) == 0 || fields[0] == "sl" {
				continue
			}
			if len(fields) < 8 {
				return nil, fmt.Errorf("a row of the kernel's socket table has %d fields", len(fields))
			}
			host, portHex, found := strings.Cut(fields[1], ":")
			if !found {
				return nil, errors.New("a row of the kernel's socket table has no port")
			}
			rowPort, err := strconv.ParseUint(portHex, 16, 16)
			if err != nil {
				return nil, fmt.Errorf("a row of the kernel's socket table has the port %q", portHex)
			}
			if fields[3] != "0A" || int(rowPort) != port {
				continue
			}
			ip, err := tableAddress(host, table.v6)
			if err != nil {
				return nil, err
			}
			if !reachesLoopback(ip) {
				continue
			}
			uid, err := strconv.ParseUint(fields[7], 10, 32)
			if err != nil {
				return nil, fmt.Errorf("a row of the kernel's socket table has the uid %q", fields[7])
			}
			uids = append(uids, uint32(uid))
		}
	}
	return uids, nil
}

// tableAddress reads an address as the kernel prints it: each 32-bit word of
// the address in network order, printed as a number in the host's own byte
// order ("%08X").
func tableAddress(text string, v6 bool) (net.IP, error) {
	want := 8
	if v6 {
		want = 32
	}
	if len(text) != want {
		return nil, fmt.Errorf("a row of the kernel's socket table has the address %q", text)
	}
	ip := make(net.IP, 0, want/2)
	for i := 0; i < len(text); i += 8 {
		word, err := hex.DecodeString(text[i : i+8])
		if err != nil {
			return nil, fmt.Errorf("a row of the kernel's socket table has the address %q", text)
		}
		var buf [4]byte
		binary.NativeEndian.PutUint32(buf[:], binary.BigEndian.Uint32(word))
		ip = append(ip, buf[:]...)
	}
	return ip, nil
}

// reachesLoopback: a listener bound to ip receives connections to 127.0.0.1.
func reachesLoopback(ip net.IP) bool {
	if v4 := ip.To4(); v4 != nil {
		return v4.Equal(net.IPv4(127, 0, 0, 1)) || v4.Equal(net.IPv4zero)
	}
	return ip.Equal(net.IPv6unspecified)
}
