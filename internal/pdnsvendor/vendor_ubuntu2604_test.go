package pdnsvendor

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"testing"
)

// The fixture is /usr/lib/systemd/system/pdns.service unpacked (dpkg-deb -x)
// from Ubuntu 26.04's pdns-server_5.0.2-1build1_amd64.deb (resolute universe,
// .deb sha256 595a4e29e9f8e67bd0a45b050b006ecfa1ee74266392c8a377aa3e3e5bacdc56),
// read on 17 Dec 2026 and seen again on the installed machine.
const ubuntu2604UnitFixture = "testdata/ubuntu2604-pdns-server-5.0.2-1build1.service"

const ubuntu2604UnitSHA256 = "60de4d7e6ccc04520320e4736fe3df6e03d1ceeb23184083a4ed9e604e4adea4"

// Ubuntu 26.04's PowerDNS 5.0.2 package ships Debian 13's certified unit byte
// for byte, so the one exact-bytes rule accepts it with nothing loosened, and a
// unit that differs in any byte is still refused.
func TestUbuntu2604PowerDNSUnitIsTheCertifiedDebian13Unit(t *testing.T) {
	data, err := os.ReadFile(ubuntu2604UnitFixture)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != ubuntu2604UnitSHA256 {
		t.Fatalf("fixture digest %s, want %s (the fixture must stay the package's own bytes)", got, ubuntu2604UnitSHA256)
	}
	if !bytes.Equal(data, []byte(CertifiedDebian13Unit)) {
		t.Fatal("Ubuntu 26.04's unit is no longer Debian 13's certified unit")
	}
	if err := VerifyBytes(data); err != nil {
		t.Fatalf("Ubuntu 26.04's package unit refused: %v", err)
	}
	for _, index := range []int{0, bytes.Index(data, []byte("ExecStart=")) + len("ExecStart="), bytes.Index(data, []byte("User=pdns")) + len("User="), len(data) - 1} {
		changed := bytes.Clone(data)
		changed[index] ^= 0x20
		if err := VerifyBytes(changed); err == nil {
			t.Fatalf("a unit changed at byte %d was accepted", index)
		}
	}
	for _, changed := range [][]byte{
		append(bytes.Clone(data), '\n'),
		data[:len(data)-1],
		bytes.Replace(data, []byte("ProtectSystem=full\n"), nil, 1),
		bytes.Replace(data, []byte("[Install]\n"), []byte("ExecStartPre=/bin/true\n[Install]\n"), 1),
	} {
		if err := VerifyBytes(changed); err == nil {
			t.Fatalf("a changed unit was accepted:\n%s", changed)
		}
	}
}
