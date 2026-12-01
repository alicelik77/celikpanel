package loopbackowner

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// row prints one listening row as the kernel does on this host.
func row(addr [4]byte, port int, state string, uid int) string {
	return fmt.Sprintf("   0: %08X:%04X 00000000:0000 %s 00000000:00000000 00:00000000 00000000 %5d        0 12345 1 0000000000000000 100 0 0 10 0\n",
		binary.NativeEndian.Uint32(addr[:]), port, state, uid)
}

func row6(addr [16]byte, port int, state string, uid int) string {
	text := ""
	for i := 0; i < 16; i += 4 {
		text += fmt.Sprintf("%08X", binary.NativeEndian.Uint32(addr[i:i+4]))
	}
	return fmt.Sprintf("   0: %s:%04X 00000000000000000000000000000000:0000 %s 00000000:00000000 00:00000000 00000000 %5d        0 12345 1 0000000000000000 100 0 0 10 0\n",
		text, port, state, uid)
}

const header = "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"
const header6 = "  sl  local_address                         remote_address                        st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"

var (
	loopback = [4]byte{127, 0, 0, 1}
	anyV4    = [4]byte{0, 0, 0, 0}
	other127 = [4]byte{127, 0, 0, 2}
	anyV6    = [16]byte{}
	mapped   = [16]byte{10: 0xff, 11: 0xff, 12: 127, 15: 1}
	v6Loop   = [16]byte{15: 1}
)

func TestListenersWhereALoopbackConnectionLands(t *testing.T) {
	cases := []struct {
		name string
		tcp  string
		tcp6 string
		want Verdict
	}{
		{"nothing listens", header + row(loopback, 8306, "01", 0), header6, None},
		{"nginx, root's", header + row(loopback, 8306, "0A", 0) + row(loopback, 1923, "0A", 999), header6, Root},
		{"another account on 127.0.0.1", header + row(loopback, 8306, "0A", 1001), header6, Other},
		{"another account on every address", header + row(anyV4, 8306, "0A", 1001), header6, Other},
		{"another account on 127.0.0.2 only", header + row(loopback, 8306, "0A", 0) + row(other127, 8306, "0A", 1001), header6, Root},
		{"another account on :: (IPv4 too)", header + row(loopback, 8306, "0A", 0), header6 + row6(anyV6, 8306, "0A", 1001), Other},
		{"another account on ::ffff:127.0.0.1", header, header6 + row6(mapped, 8306, "0A", 1001), Other},
		{"another account on ::1 only", header + row(loopback, 8306, "0A", 0), header6 + row6(v6Loop, 8306, "0A", 1001), Root},
		{"IPv6 off", header + row(loopback, 8306, "0A", 0), "", Root},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			uids, err := Listeners(tc.tcp, tc.tcp6, 8306)
			if err != nil {
				t.Fatal(err)
			}
			if got := Decide(uids); got != tc.want {
				t.Fatalf("verdict %d, want %d (uids %v)", got, tc.want, uids)
			}
		})
	}
	if _, err := Listeners(header+"   0: zz\n", "", 8306); err == nil {
		t.Fatal("a row that cannot be read makes the answer unknown")
	}
}

func TestReadTheTables(t *testing.T) {
	dir := t.TempDir()
	oldTCP, oldTCP6 := TCPTable, TCP6Table
	t.Cleanup(func() { TCPTable, TCP6Table = oldTCP, oldTCP6 })
	TCPTable, TCP6Table = filepath.Join(dir, "tcp"), filepath.Join(dir, "tcp6")
	if got, err := Read(8306); got != Unknown || err == nil {
		t.Fatalf("no table: unknown (%d %v)", got, err)
	}
	if err := os.WriteFile(TCPTable, []byte(header+row(loopback, 8306, "0A", 0)), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := Read(8306); got != Root || err != nil {
		t.Fatalf("tcp6 missing is IPv6 off: %d %v", got, err)
	}
	// The real tables of this host can be read (whatever listens).
	TCPTable, TCP6Table = oldTCP, oldTCP6
	if _, err := os.Stat(TCPTable); err == nil {
		if got, err := Read(1); got == Unknown || err != nil {
			t.Fatalf("this host's tables: %d %v", got, err)
		}
	}
}
