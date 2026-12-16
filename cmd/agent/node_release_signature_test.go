package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/openpgp"
	"golang.org/x/crypto/openpgp/armor"
	"golang.org/x/crypto/openpgp/packet"
)

// D-054: a Node.js download is installed only when its publisher's signature
// verifies. The keys in these tests are made here; no real releaser's private
// key exists to use.

// The README of nodejs/node ("Release keys", 16 December 2026) lists these
// current releasers, and only these are pinned.
var nodeReadmeFingerprints = map[string]string{
	"5BE8A3F6C8A5C01D106C0AD820B1A390B168D356": "Antoine du Hamel",
	"DD792F5973C6DE52C432CBDAC77ABFA00DDBF2B7": "Juan José Arboleda",
	"F97B429D4DB00B9643F6A4C645D265CD0412B8B5": "Marco Ippolito",
	"890C08DB8579162FEE0DF9DB8BEAB4DFCF555EF4": "Rafael Gonzaga",
	"C82FA3AE1CBEDC6BE46B9360C43CEC45C17AB93C": "Richard Lau",
	"108F52B48DB57BB0CC439B2997B01419BD92F80A": "Ruy Adorno",
	"655F3B5C1FB3FA8D1A0CA6BDE4A7D232B936D2FD": "Stewart X Addison",
	"A363A499291CBBC940DD62E41F10027AF002F8B0": "Ulises Gascón",
}

// Keys Node.js has reported revoked or compromised: never pinned, whatever
// release they signed. CC68… is Marco Ippolito's previous key, revoked on
// 9 December 2026 as compromised (nodejs/node commit ad642ad,
// nodejs/release-keys pull request #60); 1C05…9DFA is Danielle Adams's key
// revoked in 2024 (nodejs/release-keys pull request #28).
var nodeRevokedFingerprints = []string{
	"CC68F5A3106FF448322E48ED27F5E38D5B0A215F",
	"1C050899334244A8AF75E53792EF661D867B9DFA",
}

func TestNodeReleaseKeysMatchTheirFingerprints(t *testing.T) {
	if len(nodeReleaseKeys) != len(nodeReadmeFingerprints) {
		t.Fatalf("%d pinned keys, want %d", len(nodeReleaseKeys), len(nodeReadmeFingerprints))
	}
	for _, pin := range nodeReleaseKeys {
		if nodeReadmeFingerprints[pin.Fingerprint] != pin.Releaser {
			t.Errorf("%s %s is not the README's", pin.Releaser, pin.Fingerprint)
		}
		if pin.Source == "" || pin.Fetched == "" {
			t.Errorf("%s: no source or date", pin.Releaser)
		}
		if slices.Contains(nodeRevokedFingerprints, pin.Fingerprint) {
			t.Errorf("%s %s is a key Node.js revoked", pin.Releaser, pin.Fingerprint)
		}
		keys, err := nodeReadArmoredKeys(pin.Armored)
		if err != nil {
			t.Fatalf("%s: %v", pin.Releaser, err)
		}
		if keys[0].Fingerprint != pin.Fingerprint {
			t.Errorf("%s: the material gives %s, the fingerprint written beside it is %s", pin.Releaser, keys[0].Fingerprint, pin.Fingerprint)
		}
	}
	signers, err := nodeSignersFrom(nodeReleaseKeys)
	if err != nil {
		t.Fatal(err)
	}
	// Ulises Gascón signs with his signing subkey.
	if !slices.ContainsFunc(signers, func(s nodeSigner) bool {
		return s.Fingerprint == "C2B25D9B4272DB29565BA87F3C7824F39A895758" && s.Releaser == "Ulises Gascón"
	}) {
		t.Fatal("Ulises Gascón's signing subkey is not a signer")
	}
	for _, signer := range signers {
		if slices.Contains(nodeRevokedFingerprints, signer.Fingerprint) {
			t.Errorf("a key Node.js revoked signs: %s", signer.Fingerprint)
		}
	}

	// A fingerprint that is not the material's refuses the whole list.
	changed := slices.Clone(nodeReleaseKeys)
	changed[0].Fingerprint = "5BE8A3F6C8A5C01D106C0AD820B1A390B168D357"
	if _, err := nodeSignersFrom(changed); err == nil {
		t.Fatal("a wrong fingerprint beside a key was accepted")
	}
	changed = slices.Clone(nodeReleaseKeys)
	changed[0].Armored, changed[1].Armored = changed[1].Armored, changed[0].Armored
	if _, err := nodeSignersFrom(changed); err == nil {
		t.Fatal("key material under another releaser's fingerprint was accepted")
	}
	changed = slices.Clone(nodeReleaseKeys)
	changed[7].Signing = []string{"0000000000000000000000000000000000000000"}
	if _, err := nodeSignersFrom(changed); err == nil {
		t.Fatal("a signing key not in the material was accepted")
	}
}

// The real files of the newest release of every line the panel offers on 16
// December 2026 (the three newest LTS lines, ListNodeLTS).
func TestNodeReleaseSumsRealSignatures(t *testing.T) {
	signers, err := nodeSignersFrom(nodeReleaseKeys)
	if err != nil {
		t.Fatal(err)
	}
	for version, releaser := range map[string]string{
		"26.15.0": "Antoine du Hamel", // EdDSA
		"24.24.0": "Antoine du Hamel", // EdDSA
		"22.24.0": "Antoine du Hamel", // EdDSA
	} {
		sums, err := os.ReadFile(filepath.Join("testdata", "node-release", "v"+version+"-SHASUMS256.txt"))
		if err != nil {
			t.Fatal(err)
		}
		signature, err := os.ReadFile(filepath.Join("testdata", "node-release", "v"+version+"-SHASUMS256.txt.sig"))
		if err != nil {
			t.Fatal(err)
		}
		signer, err := verifyNodeReleaseSums(sums, signature, signers, time.Now())
		if err != nil || signer.Releaser != releaser {
			t.Fatalf("%s: signer %q, %v", version, signer.Releaser, err)
		}
		if _, err := nodeSumFor(sums, "node-v"+version+"-linux-x64.tar.xz"); err != nil {
			t.Fatalf("%s: %v", version, err)
		}
		changed := bytes.Replace(sums, []byte("linux-x64.tar.xz"), []byte("linux-x64.tar.xy"), 1)
		if _, err := verifyNodeReleaseSums(changed, signature, signers, time.Now()); nodeReleaseCode(err) != nodeReleaseRefused {
			t.Fatalf("%s: a changed list was not refused: %v", version, err)
		}
		without := slices.DeleteFunc(slices.Clone(signers), func(s nodeSigner) bool { return s.Releaser == releaser })
		if _, err := verifyNodeReleaseSums(sums, signature, without, time.Now()); nodeReleaseCode(err) != nodeReleaseRefused {
			t.Fatalf("%s: a signer that is not pinned was accepted: %v", version, err)
		}
	}
}

// v20.20.2, the newest release of line 20, is signed only with Marco Ippolito's
// previous key CC68…215F, which Node.js revoked on 9 December 2026 as
// compromised. The real files, byte for byte nodejs.org's, are now refused,
// and installing them installs nothing.
func TestNodeReleaseSignedWithTheRevokedKeyIsRefused(t *testing.T) {
	signers, err := nodeSignersFrom(nodeReleaseKeys)
	if err != nil {
		t.Fatal(err)
	}
	sums, err := os.ReadFile(filepath.Join("testdata", "node-release", "v20.20.2-SHASUMS256.txt"))
	if err != nil {
		t.Fatal(err)
	}
	signature, err := os.ReadFile(filepath.Join("testdata", "node-release", "v20.20.2-SHASUMS256.txt.sig"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = verifyNodeReleaseSums(sums, signature, signers, time.Now())
	if nodeReleaseCode(err) != nodeReleaseRefused || !strings.Contains(err.Error(), "27F5E38D5B0A215F") {
		t.Fatalf("v20.20.2 signed with the revoked key: %v", err)
	}

	dir := nodeTestRuntimes(t)
	resetNodeRefused(t)
	nodeTestTrust(t, signers)
	nodeTestRelease(t, "20.20.2", map[string][]byte{
		"SHASUMS256.txt":                 sums,
		"SHASUMS256.txt.sig":             signature,
		"node-v20.20.2-linux-x64.tar.xz": []byte("never fetched"),
	})
	got := installNodeVerified(context.Background(), "20.20.2", "x64")
	if got.Installed || got.ErrorCode != nodeReleaseRefused {
		t.Fatalf("install of v20.20.2: %+v", got)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("something was written: %v", entries)
	}
}

// --- keys and signatures made in the test ---

type nodeTestKey struct {
	pin  nodeReleaseKey
	sign func(data []byte) []byte
}

func nodeTestPacket(tag byte, body []byte) []byte {
	out := []byte{0xC0 | tag}
	switch {
	case len(body) < 192:
		out = append(out, byte(len(body)))
	case len(body) < 8384:
		length := len(body) - 192
		out = append(out, byte(length>>8)+192, byte(length))
	default:
		out = append(out, 255, 0, 0, 0, 0)
		binary.BigEndian.PutUint32(out[len(out)-4:], uint32(len(body)))
	}
	return append(out, body...)
}

func nodeTestMPI(value []byte) []byte {
	for len(value) > 0 && value[0] == 0 {
		value = value[1:]
	}
	bits := 0
	if len(value) > 0 {
		bits = (len(value)-1)*8 + 8 - leadingZeroBits(value[0])
	}
	return append([]byte{byte(bits >> 8), byte(bits)}, value...)
}

func leadingZeroBits(b byte) int {
	n := 0
	for mask := byte(0x80); mask != 0 && b&mask == 0; mask >>= 1 {
		n++
	}
	return n
}

func nodeTestArmor(t *testing.T, packets []byte) string {
	t.Helper()
	var out bytes.Buffer
	w, err := armor.Encode(&out, "PGP PUBLIC KEY BLOCK", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.Write(packets)
	w.Close()
	return out.String()
}

type nodeSigOptions struct {
	sigType   byte
	hash      byte
	noCreated bool
	critical  bool
	expired   bool
}

// newNodeEd25519TestKey makes an Ed25519 key, its public key block and a
// signer that writes version 4 binary-document signatures as GnuPG does.
func newNodeEd25519TestKey(t *testing.T, name string, options nodeSigOptions) nodeTestKey {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	body := []byte{4, 0x67, 0, 0, 0, 22, byte(len(nodeEd25519OID))}
	body = append(body, nodeEd25519OID...)
	body = append(body, nodeTestMPI(append([]byte{0x40}, public...))...)
	fingerprint := sha1.Sum(append([]byte{0x99, byte(len(body) >> 8), byte(len(body))}, body...))
	armored := nodeTestArmor(t, nodeTestPacket(nodePacketPublicKey, body))
	if options.sigType == 0 && options.hash == 0 {
		options.hash = 8
	}
	sign := func(data []byte) []byte {
		var hashed []byte
		if !options.noCreated {
			created := []byte{5, 2, 0, 0, 0, 0}
			binary.BigEndian.PutUint32(created[2:], uint32(time.Now().Add(-48*time.Hour).Unix()))
			hashed = append(hashed, created...)
		}
		if options.expired {
			hashed = append(hashed, 5, 3, 0, 0, 0, 60)
		}
		hashed = append(hashed, 22, 33, 4)
		hashed = append(hashed, fingerprint[:]...)
		if options.critical {
			hashed = append(hashed, 2, 0x80|40, 0)
		}
		portion := []byte{4, options.sigType, 22, options.hash, byte(len(hashed) >> 8), byte(len(hashed))}
		portion = append(portion, hashed...)
		trailer := []byte{4, 0xFF, 0, 0, 0, 0}
		binary.BigEndian.PutUint32(trailer[2:], uint32(len(portion)))
		digestInput := append(append(slices.Clone(data), portion...), trailer...)
		var digest []byte
		switch options.hash {
		case 2:
			sum := sha1.Sum(digestInput)
			digest = sum[:]
		default:
			sum := sha256.Sum256(digestInput)
			digest = sum[:]
		}
		signature := ed25519.Sign(private, digest)
		packetBody := append(slices.Clone(portion), 0, 0, digest[0], digest[1])
		packetBody = append(packetBody, nodeTestMPI(signature[:32])...)
		packetBody = append(packetBody, nodeTestMPI(signature[32:])...)
		return nodeTestPacket(nodePacketSignature, packetBody)
	}
	return nodeTestKey{
		pin:  nodeReleaseKey{Releaser: name, Fingerprint: strings.ToUpper(hex.EncodeToString(fingerprint[:])), Armored: armored},
		sign: sign,
	}
}

// newNodeRSATestKey makes an RSA key with x/crypto's OpenPGP, an implementation
// independent of the verifier.
func newNodeRSATestKey(t *testing.T, name string) nodeTestKey {
	t.Helper()
	return newNodeRSATestKeyOfSize(t, name, 2048)
}

func newNodeRSATestKeyOfSize(t *testing.T, name string, bits int) nodeTestKey {
	t.Helper()
	config := &packet.Config{RSABits: bits, DefaultHash: 0}
	entity, err := openpgp.NewEntity(name, "", name+"@example.test", config)
	if err != nil {
		t.Fatal(err)
	}
	var public bytes.Buffer
	w, err := armor.Encode(&public, openpgp.PublicKeyType, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := entity.Serialize(w); err != nil {
		t.Fatal(err)
	}
	w.Close()
	return nodeTestKey{
		pin: nodeReleaseKey{Releaser: name, Fingerprint: strings.ToUpper(hex.EncodeToString(entity.PrimaryKey.Fingerprint[:])), Armored: public.String()},
		sign: func(data []byte) []byte {
			var signature bytes.Buffer
			if err := openpgp.DetachSign(&signature, entity, bytes.NewReader(data), config); err != nil {
				t.Fatal(err)
			}
			return signature.Bytes()
		},
	}
}

func nodeTestSigners(t *testing.T, keys ...nodeTestKey) []nodeSigner {
	t.Helper()
	var pins []nodeReleaseKey
	for _, key := range keys {
		pins = append(pins, key.pin)
	}
	signers, err := nodeSignersFrom(pins)
	if err != nil {
		t.Fatal(err)
	}
	return signers
}

const nodeTestSums = "1111111111111111111111111111111111111111111111111111111111111111  node-v22.99.0-linux-arm64.tar.xz\n" +
	"2222222222222222222222222222222222222222222222222222222222222222  node-v22.99.0-linux-x64.tar.xz\n"

func TestNodeReleaseSumsSignedByAPinnedKey(t *testing.T) {
	for _, key := range []nodeTestKey{
		newNodeEd25519TestKey(t, "Ed25519 releaser", nodeSigOptions{}),
		newNodeRSATestKey(t, "RSA releaser"),
	} {
		signers := nodeTestSigners(t, key)
		signer, err := verifyNodeReleaseSums([]byte(nodeTestSums), key.sign([]byte(nodeTestSums)), signers, time.Now())
		if err != nil || signer.Releaser != key.pin.Releaser || signer.Fingerprint != key.pin.Fingerprint {
			t.Fatalf("%s: %+v %v", key.pin.Releaser, signer, err)
		}
	}
}

func TestNodeReleaseSumsWrongSignatureIsRefused(t *testing.T) {
	for _, key := range []nodeTestKey{
		newNodeEd25519TestKey(t, "Ed25519 releaser", nodeSigOptions{}),
		newNodeRSATestKey(t, "RSA releaser"),
	} {
		signers := nodeTestSigners(t, key)
		signature := key.sign([]byte(nodeTestSums))
		// Another list under the same signature.
		other := strings.Replace(nodeTestSums, "2222", "3333", 1)
		if _, err := verifyNodeReleaseSums([]byte(other), signature, signers, time.Now()); nodeReleaseCode(err) != nodeReleaseRefused {
			t.Fatalf("%s: another list was accepted: %v", key.pin.Releaser, err)
		}
		// The signature's last byte changed: the quick 16-bit check still
		// matches, the key's own check must refuse it.
		broken := slices.Clone(signature)
		broken[len(broken)-1] ^= 0x01
		if _, err := verifyNodeReleaseSums([]byte(nodeTestSums), broken, signers, time.Now()); nodeReleaseCode(err) != nodeReleaseRefused {
			t.Fatalf("%s: a changed signature was accepted: %v", key.pin.Releaser, err)
		}
		if _, err := verifyNodeReleaseSums([]byte(nodeTestSums), []byte("not a signature"), signers, time.Now()); nodeReleaseCode(err) != nodeReleaseRefused {
			t.Fatalf("%s: garbage was accepted: %v", key.pin.Releaser, err)
		}
		if _, err := verifyNodeReleaseSums([]byte(nodeTestSums), append(slices.Clone(signature), signature...), signers, time.Now()); nodeReleaseCode(err) != nodeReleaseRefused {
			t.Fatalf("%s: two packets were accepted: %v", key.pin.Releaser, err)
		}
	}
}

func TestNodeReleaseSumsSignedByAKeyNotPinnedIsRefused(t *testing.T) {
	pinned := newNodeEd25519TestKey(t, "Pinned releaser", nodeSigOptions{})
	for _, other := range []nodeTestKey{
		newNodeEd25519TestKey(t, "Unknown releaser", nodeSigOptions{}),
		newNodeRSATestKey(t, "Unknown RSA releaser"),
	} {
		_, err := verifyNodeReleaseSums([]byte(nodeTestSums), other.sign([]byte(nodeTestSums)), nodeTestSigners(t, pinned), time.Now())
		if nodeReleaseCode(err) != nodeReleaseRefused || !strings.Contains(err.Error(), "not signed by a Node.js releaser key this panel knows") {
			t.Fatalf("%s: %v", other.pin.Releaser, err)
		}
	}
}

func TestNodeReleaseSignatureFormIsChecked(t *testing.T) {
	for name, options := range map[string]nodeSigOptions{
		"text signature":       {sigType: 0x01, hash: 8},
		"SHA-1":                {hash: 2},
		"no creation time":     {hash: 8, noCreated: true},
		"critical unknown":     {hash: 8, critical: true},
		"expired signature":    {hash: 8, expired: true},
		"unknown hash numbers": {hash: 99},
	} {
		key := newNodeEd25519TestKey(t, "Releaser", options)
		if _, err := verifyNodeReleaseSums([]byte(nodeTestSums), key.sign([]byte(nodeTestSums)), nodeTestSigners(t, key), time.Now()); nodeReleaseCode(err) != nodeReleaseRefused {
			t.Fatalf("%s was accepted: %v", name, err)
		}
	}
}

// nodeTestRelease serves one release folder: its files by name; a name mapped
// to nil answers 404.
func nodeTestRelease(t *testing.T, version string, files map[string][]byte) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name, ok := strings.CutPrefix(r.URL.Path, "/v"+version+"/")
		body := files[name]
		if !ok || body == nil {
			http.NotFound(w, r)
			return
		}
		w.Write(body)
	}))
	t.Cleanup(server.Close)
	previous := nodeDistBase
	nodeDistBase = server.URL
	t.Cleanup(func() { nodeDistBase = previous })
}

func nodeTestTrust(t *testing.T, signers []nodeSigner) {
	t.Helper()
	previous := nodeTrustedSigners
	nodeTrustedSigners = func() ([]nodeSigner, error) { return signers, nil }
	t.Cleanup(func() { nodeTrustedSigners = previous })
}

func nodeTestRuntimes(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	previous := runtimesBaseDir
	runtimesBaseDir = dir
	t.Cleanup(func() { runtimesBaseDir = previous })
	return dir
}

func resetNodeRefused(t *testing.T) {
	t.Helper()
	nodeRefusedState.Lock()
	nodeRefusedState.at = map[string]time.Time{}
	nodeRefusedState.Unlock()
	t.Cleanup(func() {
		nodeRefusedState.Lock()
		nodeRefusedState.at = map[string]time.Time{}
		nodeRefusedState.Unlock()
	})
}

func TestNodeReleaseMissingSignatureFileInstallsNothing(t *testing.T) {
	dir := nodeTestRuntimes(t)
	resetNodeRefused(t)
	key := newNodeEd25519TestKey(t, "Releaser", nodeSigOptions{})
	nodeTestTrust(t, nodeTestSigners(t, key))
	archive := []byte("archive bytes")
	sum := sha256.Sum256(archive)
	sums := hex.EncodeToString(sum[:]) + "  node-v22.99.0-linux-x64.tar.xz\n"
	nodeTestRelease(t, "22.99.0", map[string][]byte{
		"SHASUMS256.txt":                 []byte(sums),
		"SHASUMS256.txt.sig":             nil,
		"node-v22.99.0-linux-x64.tar.xz": archive,
	})
	err := installNodeRelease(context.Background(), "22.99.0", "x64")
	if nodeReleaseCode(err) != nodeReleaseUnreachable || !strings.Contains(err.Error(), "SHASUMS256.txt.sig") {
		t.Fatalf("a missing signature: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("something was written: %v", entries)
	}
	// Not a refusal: it is tried again at once.
	if nodeRefusedRecently("22.99.0") {
		t.Fatal("a release that could not be fetched was held as refused")
	}
}

func TestNodeReleaseVerifiedListWithoutTheArchiveInstallsNothing(t *testing.T) {
	dir := nodeTestRuntimes(t)
	key := newNodeRSATestKey(t, "Releaser")
	nodeTestTrust(t, nodeTestSigners(t, key))
	sums := []byte(nodeTestSums) // names 22.99.0, not 22.98.0
	nodeTestRelease(t, "22.98.0", map[string][]byte{
		"SHASUMS256.txt":                 sums,
		"SHASUMS256.txt.sig":             key.sign(sums),
		"node-v22.98.0-linux-x64.tar.xz": []byte("archive bytes"),
	})
	err := installNodeRelease(context.Background(), "22.98.0", "x64")
	if nodeReleaseCode(err) != nodeReleaseUnverified || !strings.Contains(err.Error(), "does not name node-v22.98.0-linux-x64.tar.xz") {
		t.Fatalf("an archive the list does not name: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("something was written: %v", entries)
	}
}

func TestNodeReleaseArchiveNotMatchingTheVerifiedSumInstallsNothing(t *testing.T) {
	dir := nodeTestRuntimes(t)
	key := newNodeEd25519TestKey(t, "Releaser", nodeSigOptions{})
	nodeTestTrust(t, nodeTestSigners(t, key))
	sum := sha256.Sum256([]byte("the archive Node.js published"))
	sums := []byte(hex.EncodeToString(sum[:]) + "  node-v22.99.0-linux-x64.tar.xz\n")
	nodeTestRelease(t, "22.99.0", map[string][]byte{
		"SHASUMS256.txt":                 sums,
		"SHASUMS256.txt.sig":             key.sign(sums),
		"node-v22.99.0-linux-x64.tar.xz": []byte("another archive"),
	})
	err := installNodeRelease(context.Background(), "22.99.0", "x64")
	if nodeReleaseCode(err) != nodeReleaseUnverified || !strings.Contains(err.Error(), "does not match the checksum Node.js signed") {
		t.Fatalf("an archive that differs: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("something was left: %v", entries)
	}
}

func TestNodeReleaseSignedByAnUnknownKeyIsNotFetchedAgainForADay(t *testing.T) {
	nodeTestRuntimes(t)
	resetNodeRefused(t)
	pinned := newNodeEd25519TestKey(t, "Pinned", nodeSigOptions{})
	stranger := newNodeEd25519TestKey(t, "Stranger", nodeSigOptions{})
	nodeTestTrust(t, nodeTestSigners(t, pinned))
	sums := []byte(nodeTestSums)
	fetched := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fetched++
		switch r.URL.Path {
		case "/v22.99.0/SHASUMS256.txt":
			w.Write(sums)
		case "/v22.99.0/SHASUMS256.txt.sig":
			w.Write(stranger.sign(sums))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	previous := nodeDistBase
	nodeDistBase = server.URL
	defer func() { nodeDistBase = previous }()
	start := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	now := start
	nodeNow = func() time.Time { return now }
	defer func() { nodeNow = time.Now }()

	if err := nodeInstallOnce(context.Background(), "22.99.0", "x64"); nodeReleaseCode(err) != nodeReleaseRefused {
		t.Fatalf("first: %v", err)
	}
	afterFirst := fetched
	now = start.Add(23 * time.Hour)
	if err := nodeInstallOnce(context.Background(), "22.99.0", "x64"); nodeReleaseCode(err) != nodeReleaseRefused || fetched != afterFirst {
		t.Fatalf("within a day it was fetched again (%d → %d): %v", afterFirst, fetched, err)
	}
	now = start.Add(25 * time.Hour)
	if err := nodeInstallOnce(context.Background(), "22.99.0", "x64"); nodeReleaseCode(err) != nodeReleaseRefused || fetched == afterFirst {
		t.Fatalf("after a day it was not tried again: %v", err)
	}
}

func nodeTestInstall(t *testing.T, outcomes map[string]error) *[]string {
	t.Helper()
	dir := nodeTestRuntimes(t)
	resetNodeRefused(t)
	var tried []string
	previous := installNodeRelease
	installNodeRelease = func(_ context.Context, version, _ string) error {
		tried = append(tried, version)
		if err := outcomes[version]; err != nil {
			return err
		}
		bin := filepath.Join(dir, "node", version, "bin")
		if err := os.MkdirAll(bin, 0o755); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(bin, "node"), nil, 0o755)
	}
	t.Cleanup(func() { installNodeRelease = previous })
	// The release index lists older releases of the same line: none of them
	// may be tried in place of a refused one.
	previousIndex := fetchNodeIndex
	fetchNodeIndex = func(context.Context) ([]byte, time.Time, error) {
		return []byte(`[{"version":"v22.24.0"},{"version":"v22.23.1"},{"version":"v22.23.0"},{"version":"v22.22.0"}]`), time.Now(), nil
	}
	t.Cleanup(func() { fetchNodeIndex = previousIndex })
	return &tried
}

// A refused download installs nothing: no other release is tried in its place,
// whatever the release index lists and whatever is installed (D-054).
func TestNodeInstallRefusedInstallsNothingElse(t *testing.T) {
	for _, code := range []string{nodeReleaseRefused, nodeReleaseUnreachable, nodeReleaseUnverified} {
		tried := nodeTestInstall(t, map[string]error{"22.24.0": nodeReleaseFailure(code, "failed 22.24.0")})
		got := installNodeVerified(context.Background(), "22.24.0", "x64")
		if got.Installed || got.ErrorCode != code || !strings.Contains(got.Error, "22.24.0") || !slices.Equal(*tried, []string{"22.24.0"}) {
			t.Fatalf("%s: %+v after %v", code, got, *tried)
		}
		if entries, _ := os.ReadDir(runtimesBaseDir); len(entries) != 0 {
			t.Fatalf("%s: something was installed: %v", code, entries)
		}
	}
	// With an older release of the line already installed, it stays as it is
	// and the answer is still the refusal.
	tried := nodeTestInstall(t, map[string]error{"22.24.0": nodeReleaseFailure(nodeReleaseRefused, "refused")})
	if err := os.MkdirAll(filepath.Join(runtimesBaseDir, "node", "22.23.1", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(runtimesBaseDir, "node", "22.23.1", "bin", "node"), nil, 0o755)
	got := installNodeVerified(context.Background(), "22.24.0", "x64")
	if got.Installed || got.ErrorCode != nodeReleaseRefused || !slices.Equal(*tried, []string{"22.24.0"}) {
		t.Fatalf("with 22.23.1 installed: %+v after %v", got, *tried)
	}
	tried = nodeTestInstall(t, map[string]error{"22.24.0": errors.New("extract failed")})
	got = installNodeVerified(context.Background(), "22.24.0", "x64")
	if got.Installed || got.ErrorCode != "" || len(*tried) != 1 {
		t.Fatalf("other failure: %+v", got)
	}
	tried = nodeTestInstall(t, nil)
	got = installNodeVerified(context.Background(), "22.24.0", "x64")
	if !got.Installed || got.Error != "" || !slices.Equal(*tried, []string{"22.24.0"}) {
		t.Fatalf("a verified release: %+v after %v", got, *tried)
	}
}

// An archive larger than nodeArchiveMax is refused as unverified while it is
// downloaded, and nothing is left on disk, even when it would match the sum.
func TestNodeReleaseArchiveOverTheLimitInstallsNothing(t *testing.T) {
	dir := nodeTestRuntimes(t)
	key := newNodeEd25519TestKey(t, "Releaser", nodeSigOptions{})
	nodeTestTrust(t, nodeTestSigners(t, key))
	previous := nodeArchiveMax
	nodeArchiveMax = 1024
	t.Cleanup(func() { nodeArchiveMax = previous })
	archive := bytes.Repeat([]byte("n"), 1025)
	sum := sha256.Sum256(archive)
	sums := []byte(hex.EncodeToString(sum[:]) + "  node-v22.99.0-linux-x64.tar.xz\n")
	nodeTestRelease(t, "22.99.0", map[string][]byte{
		"SHASUMS256.txt":                 sums,
		"SHASUMS256.txt.sig":             key.sign(sums),
		"node-v22.99.0-linux-x64.tar.xz": archive,
	})
	err := installNodeRelease(context.Background(), "22.99.0", "x64")
	if nodeReleaseCode(err) != nodeReleaseUnverified || !strings.Contains(err.Error(), "is larger than 1024 bytes") {
		t.Fatalf("an archive over the limit: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("something was left: %v", entries)
	}

	// The download stops at the limit: an origin that keeps sending is cut off
	// instead of being read to its end (64 MiB here, against a 1 KiB limit).
	var served atomic.Int64
	streaming := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v22.99.0/SHASUMS256.txt":
			w.Write(sums)
		case "/v22.99.0/SHASUMS256.txt.sig":
			w.Write(key.sign(sums))
		case "/v22.99.0/node-v22.99.0-linux-x64.tar.xz":
			chunk := bytes.Repeat([]byte("n"), 32<<10)
			for i := 0; i < 2048; i++ {
				n, err := w.Write(chunk)
				served.Add(int64(n))
				if err != nil {
					return
				}
			}
		default:
			http.NotFound(w, r)
		}
	}))
	previousBase := nodeDistBase
	nodeDistBase = streaming.URL
	err = installNodeRelease(context.Background(), "22.99.0", "x64")
	nodeDistBase = previousBase
	streaming.Close() // waits for the handler
	if nodeReleaseCode(err) != nodeReleaseUnverified || !strings.Contains(err.Error(), "is larger than 1024 bytes") {
		t.Fatalf("an endless archive: %v", err)
	}
	if served.Load() >= 32<<20 {
		t.Fatalf("the download was read on to %d bytes after the limit", served.Load())
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("something was left: %v", entries)
	}

	// At the limit it passes the size and the hash (unpacking then fails: the
	// bytes are not an archive): the limit is not off by one.
	nodeArchiveMax = 1025
	err = installNodeRelease(context.Background(), "22.99.0", "x64")
	if err == nil || nodeReleaseCode(err) != "" {
		t.Fatalf("an archive at the limit: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("something was left: %v", entries)
	}

	// A checksum list or a signature larger than Node.js publishes is said
	// with the same archive sentence, not as a wrong signature, and is not
	// held for a day.
	resetNodeRefused(t)
	big := bytes.Repeat([]byte("x"), nodeSumsMax+1)
	nodeTestRelease(t, "22.99.0", map[string][]byte{
		"SHASUMS256.txt":     big,
		"SHASUMS256.txt.sig": key.sign(big),
	})
	err = nodeInstallOnce(context.Background(), "22.99.0", "x64")
	if nodeReleaseCode(err) != nodeReleaseUnverified || !strings.Contains(err.Error(), "more than Node.js publishes") || nodeRefusedRecently("22.99.0") {
		t.Fatalf("a checksum list over its limit: %v", err)
	}
	nodeTestRelease(t, "22.99.0", map[string][]byte{
		"SHASUMS256.txt":     sums,
		"SHASUMS256.txt.sig": bytes.Repeat([]byte("x"), nodeSignatureMax+1),
	})
	if err := nodeInstallOnce(context.Background(), "22.99.0", "x64"); nodeReleaseCode(err) != nodeReleaseUnverified {
		t.Fatalf("a signature over its limit: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("something was left: %v", entries)
	}
}

// The verified document must be a checksum list and nothing else: a validly
// signed document that holds a matching line among other text is refused as a
// signature refusal before the name is looked up (D-054).
func TestNodeReleaseSignedDocumentThatIsNotAChecksumListIsRefused(t *testing.T) {
	dir := nodeTestRuntimes(t)
	resetNodeRefused(t)
	key := newNodeEd25519TestKey(t, "Releaser", nodeSigOptions{})
	nodeTestTrust(t, nodeTestSigners(t, key))
	archive := []byte("archive bytes")
	sum := sha256.Sum256(archive)
	line := hex.EncodeToString(sum[:]) + "  node-v22.99.0-linux-x64.tar.xz"
	// Shaped like a git commit whose message holds the line.
	document := []byte("tree 4b825dc642cb6eb9a060e54bf8d69288fbee4904\nauthor A <a@example.test> 1765000000 +0000\n\n" + line + "\n")
	nodeTestRelease(t, "22.99.0", map[string][]byte{
		"SHASUMS256.txt":                 document,
		"SHASUMS256.txt.sig":             key.sign(document),
		"node-v22.99.0-linux-x64.tar.xz": archive,
	})
	if _, err := verifyNodeReleaseSums(document, key.sign(document), nodeTestSigners(t, key), time.Now()); err != nil {
		t.Fatalf("the document's signature itself is valid: %v", err)
	}
	err := nodeInstallOnce(context.Background(), "22.99.0", "x64")
	if nodeReleaseCode(err) != nodeReleaseRefused || !strings.Contains(err.Error(), "not a Node.js checksum list") {
		t.Fatalf("a signed document that is not a checksum list: %v", err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("something was written: %v", entries)
	}
	if !nodeRefusedRecently("22.99.0") {
		t.Fatal("a refused document was not held for a day")
	}

	good := line + "\n"
	for name, sums := range map[string]string{
		"a line of other text":   "# " + good,
		"an empty line":          good + "\n" + good,
		"a Windows line end":     line + "\r\n",
		"upper-case hex":         strings.ToUpper(line[:64]) + line[64:] + "\n",
		"one space":              line[:64] + " " + line[66:] + "\n",
		"a star before the name": line[:66] + "*" + line[66:] + "\n",
		"no newline at the end":  line,
		"empty":                  "",
	} {
		if _, err := nodeSumFor([]byte(sums), "node-v22.99.0-linux-x64.tar.xz"); nodeReleaseCode(err) != nodeReleaseRefused {
			t.Errorf("%s: %v", name, err)
		}
	}
	if got, err := nodeSumFor([]byte(good+good), "node-v22.99.0-linux-x64.tar.xz"); err != nil || got != line[:64] {
		t.Fatalf("a list naming the archive twice with one sum: %q %v", got, err)
	}
}

// An RSA key below 2048 bits is refused when the pinned list is read.
func TestNodeReleaseRSAKeyBelow2048BitsIsRefused(t *testing.T) {
	small := newNodeRSATestKeyOfSize(t, "Small RSA releaser", 1024)
	if _, err := nodeSignersFrom([]nodeReleaseKey{small.pin}); err == nil || !strings.Contains(err.Error(), "unacceptable RSA key") {
		t.Fatalf("a 1024-bit RSA key: %v", err)
	}
	if _, err := nodeSignersFrom([]nodeReleaseKey{newNodeRSATestKey(t, "RSA releaser").pin}); err != nil {
		t.Fatalf("a 2048-bit RSA key: %v", err)
	}
}

// The runtime drawer's "newer patch" note does not call a release whose
// signature was refused available again within a day.
func TestNodePatchesWithholdARefusedRelease(t *testing.T) {
	resetNodeRefused(t)
	index := []byte(`[{"version":"v22.24.0","lts":"Jod"},{"version":"v22.23.1","lts":"Jod"},{"version":"v22.14.0","lts":"Jod"}]`)
	patches, _ := nodePatchesFrom(index, []string{"22.14.0"})
	if patches[0].Newest != "22.24.0" {
		t.Fatalf("before: %+v", patches[0])
	}
	start := time.Now()
	nodeNow = func() time.Time { return start }
	defer func() { nodeNow = time.Now }()
	noteNodeRefused("22.24.0")
	patches, _ = nodePatchesFrom(index, []string{"22.14.0"})
	if patches[0].Newest != "22.23.1" || !patches[0].Newer {
		t.Fatalf("a refused release was called available: %+v", patches[0])
	}
	nodeNow = func() time.Time { return start.Add(nodeRefusedHold) }
	patches, _ = nodePatchesFrom(index, []string{"22.14.0"})
	if patches[0].Newest != "22.24.0" {
		t.Fatalf("after a day: %+v", patches[0])
	}
}

// The three failures are told apart by their code, which the Panel turns into
// its sentence.
func TestNodeReleaseFailuresHaveDistinctCodes(t *testing.T) {
	codes := map[string]bool{nodeReleaseUnreachable: true, nodeReleaseRefused: true, nodeReleaseUnverified: true}
	if len(codes) != 3 {
		t.Fatal("codes are not distinct")
	}
	if nodeReleaseCode(fmt.Errorf("wrapped: %w", nodeReleaseFailure(nodeReleaseRefused, "x"))) != nodeReleaseRefused {
		t.Fatal("a wrapped failure lost its code")
	}
	if nodeReleaseCode(errors.New("plain")) != "" {
		t.Fatal("a plain error has a code")
	}
}
