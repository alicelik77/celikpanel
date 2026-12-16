package main

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rsa"
	"crypto/sha1"
	_ "crypto/sha256"
	_ "crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/openpgp/armor"
	"golang.org/x/crypto/openpgp/packet"
)

// A Node.js release is trusted only through its publisher's signature (D-054).
// SHASUMS256.txt and the archive come from the same origin over TLS; whoever
// can serve that origin could serve both. So SHASUMS256.txt is used only when
// its detached signature, SHASUMS256.txt.sig from the same folder, verifies
// against a Node.js releaser's key pinned in node_release_keys.go, and the
// archive is then checked against that signed list. There is no fallback to an
// unsigned list.
//
// The detached binary signature is used rather than the clear-signed
// SHASUMS256.txt.asc: it covers the file's exact bytes, so no clear-text
// canonicalisation (dash escaping, line endings, trailing spaces) has to be
// re-implemented. The webmail's verifier (verifyRoundcubeSignature) uses
// golang.org/x/crypto/openpgp, which cannot read EdDSA keys; most current
// Node.js releasers sign with Ed25519. This verifier therefore reads only what
// Node.js uses: version 4 keys and signatures, RSA (at least 2048 bits) and
// EdDSA on Ed25519, SHA-256/384/512, a binary-document signature. Packet framing
// is x/crypto's (armor, packet.OpaqueReader); every other byte is checked here.
//
// Bir Node.js sürümüne yalnız yayımcısının imzasıyla güvenilir. SHASUMS256.txt,
// aynı klasördeki ayrık imzası (SHASUMS256.txt.sig) koda sabitlenmiş bir Node.js
// yayımcı anahtarıyla doğrulanınca kullanılır; arşiv bu imzalı listeyle
// denetlenir. İmzasız listeye geri dönüş yoktur.

const (
	nodeSumsMax      = 64 << 10
	nodeSignatureMax = 16 << 10

	// The three ways a Node.js download is not installed, as the Panel and the
	// screen tell them apart (D-024).
	nodeReleaseUnreachable = "node_signature_unreachable" // a file could not be fetched: try again
	nodeReleaseRefused     = "node_signature_refused"     // wrong signature or a key the panel does not know
	nodeReleaseUnverified  = "node_archive_unverified"    // the signed list does not name the archive, the archive differs, or a file is too large
)

// nodeArchiveMax bounds a release archive's download: a Node.js archive is
// about 30 MB, so an origin that sends more is refused before it fills the
// disk. A variable so a test can lower it.
var nodeArchiveMax int64 = 256 << 20

// nodeSumsLine is the only form a line of a verified SHASUMS256.txt may have
// (D-054): a lower-case SHA-256, two spaces and a file name of the characters
// Node.js's lists use. A signed document with any other line is not a
// checksum list, whoever signed it.
var nodeSumsLine = regexp.MustCompile(`^[0-9a-f]{64}  [A-Za-z0-9._/-]+$`)

// nodeReleaseError is a Node.js download that was not installed, with the one
// of the three codes above that says why.
type nodeReleaseError struct {
	Code string
	Err  error
}

func (e *nodeReleaseError) Error() string { return e.Err.Error() }
func (e *nodeReleaseError) Unwrap() error { return e.Err }

func nodeReleaseFailure(code, format string, args ...any) error {
	return &nodeReleaseError{Code: code, Err: fmt.Errorf(format, args...)}
}

// nodeReleaseCode is the code of a Node.js download failure, or "" for any
// other error.
func nodeReleaseCode(err error) string {
	var failure *nodeReleaseError
	if errors.As(err, &failure) {
		return failure.Code
	}
	return ""
}

// nodeSigner is one key that may sign a Node.js release.
type nodeSigner struct {
	Releaser    string
	Fingerprint string
	keyID       uint64
	algo        packet.PublicKeyAlgorithm
	rsa         *rsa.PublicKey
	ed25519     ed25519.PublicKey
}

// nodeOpenPGPKey is one public key or subkey packet as read from key material.
type nodeOpenPGPKey struct {
	Fingerprint string
	Subkey      bool
	algo        packet.PublicKeyAlgorithm
	rsa         *rsa.PublicKey
	ed25519     ed25519.PublicKey
}

const (
	nodePacketPublicKey    = 6
	nodePacketPublicSubkey = 14
	nodePacketSignature    = 2
	nodeAlgoEdDSA          = packet.PublicKeyAlgorithm(22)
)

// The Ed25519 curve's OID as OpenPGP writes it (RFC 9580, 9.2: 1.3.6.1.4.1.11591.15.1).
var nodeEd25519OID = []byte{0x2B, 0x06, 0x01, 0x04, 0x01, 0xDA, 0x47, 0x0F, 0x01}

// nodeReadMPI reads one OpenPGP multiprecision integer and returns its bytes
// (without leading zeros) and the rest.
func nodeReadMPI(data []byte) ([]byte, []byte, error) {
	if len(data) < 2 {
		return nil, nil, errors.New("truncated number")
	}
	bits := int(binary.BigEndian.Uint16(data))
	size := (bits + 7) / 8
	if len(data)-2 < size {
		return nil, nil, errors.New("truncated number")
	}
	value := data[2 : 2+size]
	for len(value) > 0 && value[0] == 0 {
		value = value[1:]
	}
	return value, data[2+size:], nil
}

// nodeParseKeyPacket reads a version 4 public key or subkey packet body. Keys of
// another algorithm are returned without key material (they cannot sign here).
func nodeParseKeyPacket(body []byte, subkey bool) (nodeOpenPGPKey, error) {
	if len(body) < 6 || body[0] != 4 {
		return nodeOpenPGPKey{}, errors.New("not a version 4 public key")
	}
	if len(body) > 0xFFFF {
		return nodeOpenPGPKey{}, errors.New("public key too large")
	}
	sum := sha1.New()
	sum.Write([]byte{0x99, byte(len(body) >> 8), byte(len(body))})
	sum.Write(body)
	key := nodeOpenPGPKey{
		Fingerprint: strings.ToUpper(hex.EncodeToString(sum.Sum(nil))),
		Subkey:      subkey,
		algo:        packet.PublicKeyAlgorithm(body[5]),
	}
	rest := body[6:]
	switch key.algo {
	case packet.PubKeyAlgoRSA, packet.PubKeyAlgoRSASignOnly:
		n, rest, err := nodeReadMPI(rest)
		if err != nil {
			return key, err
		}
		e, rest, err := nodeReadMPI(rest)
		if err != nil {
			return key, err
		}
		if len(rest) != 0 {
			return key, errors.New("trailing bytes after an RSA key")
		}
		modulus := new(big.Int).SetBytes(n)
		exponent := new(big.Int).SetBytes(e)
		if modulus.BitLen() < 2048 || !exponent.IsInt64() || exponent.Int64() < 3 || exponent.Int64() > 1<<31-1 || exponent.Bit(0) == 0 {
			return key, errors.New("unacceptable RSA key")
		}
		key.algo = packet.PubKeyAlgoRSA
		key.rsa = &rsa.PublicKey{N: modulus, E: int(exponent.Int64())}
	case nodeAlgoEdDSA:
		if len(rest) < 1 || int(rest[0]) == 0 || int(rest[0]) == 0xFF || len(rest) < 1+int(rest[0]) {
			return key, errors.New("truncated curve name")
		}
		oid := rest[1 : 1+int(rest[0])]
		point, rest, err := nodeReadMPI(rest[1+int(rest[0]):])
		if err != nil {
			return key, err
		}
		if len(rest) != 0 {
			return key, errors.New("trailing bytes after an EdDSA key")
		}
		if !bytes.Equal(oid, nodeEd25519OID) {
			// Another curve: not usable here, but still a key with a fingerprint.
			return key, nil
		}
		if len(point) != 1+ed25519.PublicKeySize || point[0] != 0x40 {
			return key, errors.New("malformed Ed25519 point")
		}
		key.ed25519 = ed25519.PublicKey(bytes.Clone(point[1:]))
	}
	return key, nil
}

// nodeReadArmoredKeys reads every public key and subkey packet of one armored
// public key block; the first must be the primary key.
func nodeReadArmoredKeys(armored string) ([]nodeOpenPGPKey, error) {
	block, err := armor.Decode(strings.NewReader(armored))
	if err != nil {
		return nil, fmt.Errorf("key block unreadable: %v", err)
	}
	if block.Type != "PGP PUBLIC KEY BLOCK" {
		return nil, fmt.Errorf("not a public key block: %q", block.Type)
	}
	reader := packet.NewOpaqueReader(block.Body)
	var keys []nodeOpenPGPKey
	for {
		opaque, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("key block unreadable: %v", err)
		}
		switch opaque.Tag {
		case nodePacketPublicKey, nodePacketPublicSubkey:
			if (opaque.Tag == nodePacketPublicKey) != (len(keys) == 0) {
				return nil, errors.New("a key block must hold exactly one primary key, first")
			}
			key, err := nodeParseKeyPacket(opaque.Contents, opaque.Tag == nodePacketPublicSubkey)
			if err != nil {
				return nil, err
			}
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return nil, errors.New("no public key in the block")
	}
	return keys, nil
}

// nodeSignersFrom turns pinned keys into the signers they allow. Every pinned
// fingerprint must be the one the material gives, and every signing key must be
// in the material and usable; otherwise the whole list is refused.
func nodeSignersFrom(pinned []nodeReleaseKey) ([]nodeSigner, error) {
	var signers []nodeSigner
	for _, pin := range pinned {
		keys, err := nodeReadArmoredKeys(pin.Armored)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", pin.Releaser, err)
		}
		if keys[0].Fingerprint != pin.Fingerprint {
			return nil, fmt.Errorf("%s: the key material gives %s, not the pinned %s", pin.Releaser, keys[0].Fingerprint, pin.Fingerprint)
		}
		signing := pin.Signing
		if len(signing) == 0 {
			signing = []string{pin.Fingerprint}
		}
		for _, fingerprint := range signing {
			found := false
			for _, key := range keys {
				if key.Fingerprint != fingerprint {
					continue
				}
				found = true
				if key.rsa == nil && key.ed25519 == nil {
					return nil, fmt.Errorf("%s: signing key %s is of a kind this verifier does not read", pin.Releaser, fingerprint)
				}
				raw, _ := hex.DecodeString(fingerprint)
				signers = append(signers, nodeSigner{
					Releaser: pin.Releaser, Fingerprint: fingerprint, keyID: binary.BigEndian.Uint64(raw[12:]),
					algo: key.algo, rsa: key.rsa, ed25519: key.ed25519,
				})
			}
			if !found {
				return nil, fmt.Errorf("%s: signing key %s is not in the key material", pin.Releaser, fingerprint)
			}
		}
	}
	return signers, nil
}

var nodePinnedSigners = sync.OnceValues(func() ([]nodeSigner, error) {
	return nodeSignersFrom(nodeReleaseKeys)
})

// nodeTrustedSigners are the keys a release must be signed with: the pinned
// ones. Tests replace it with keys they make.
var nodeTrustedSigners = nodePinnedSigners

// nodeSignature is one parsed version 4 signature packet.
type nodeSignature struct {
	algo     packet.PublicKeyAlgorithm
	hash     crypto.Hash
	hashed   []byte // version through hashed subpackets, as the trailer covers it
	left16   [2]byte
	created  time.Time
	expires  time.Duration
	issuer   uint64
	rsaSig   []byte
	edR, edS []byte
}

var nodeSignatureHashes = map[byte]crypto.Hash{8: crypto.SHA256, 9: crypto.SHA384, 10: crypto.SHA512}

// nodeSubpackets walks one subpacket area and calls visit for each.
func nodeSubpackets(area []byte, visit func(kind byte, critical bool, data []byte) error) error {
	for len(area) > 0 {
		var length int
		switch first := int(area[0]); {
		case first < 192:
			length, area = first, area[1:]
		case first < 255:
			if len(area) < 2 {
				return errors.New("truncated subpacket")
			}
			length, area = (first-192)<<8+int(area[1])+192, area[2:]
		default:
			if len(area) < 5 {
				return errors.New("truncated subpacket")
			}
			length, area = int(binary.BigEndian.Uint32(area[1:5])), area[5:]
		}
		if length < 1 || length > len(area) {
			return errors.New("malformed subpacket length")
		}
		if err := visit(area[0]&0x7F, area[0]&0x80 != 0, area[1:length]); err != nil {
			return err
		}
		area = area[length:]
	}
	return nil
}

// nodeParseSignature reads a binary detached signature: exactly one version 4
// signature packet over a binary document, nothing before or after it.
func nodeParseSignature(raw []byte) (nodeSignature, error) {
	reader := packet.NewOpaqueReader(bytes.NewReader(raw))
	opaque, err := reader.Next()
	if err != nil {
		return nodeSignature{}, fmt.Errorf("the signature file is not an OpenPGP signature: %v", err)
	}
	if opaque.Tag != nodePacketSignature {
		return nodeSignature{}, fmt.Errorf("the signature file holds packet type %d, not a signature", opaque.Tag)
	}
	if _, err := reader.Next(); err != io.EOF {
		return nodeSignature{}, errors.New("the signature file holds more than one packet")
	}
	body := opaque.Contents
	if len(body) < 6 || body[0] != 4 {
		return nodeSignature{}, errors.New("not a version 4 signature")
	}
	if body[1] != 0x00 {
		return nodeSignature{}, fmt.Errorf("signature type 0x%02x is not a binary-document signature", body[1])
	}
	sig := nodeSignature{algo: packet.PublicKeyAlgorithm(body[2])}
	hash, ok := nodeSignatureHashes[body[3]]
	if !ok {
		return nodeSignature{}, fmt.Errorf("hash algorithm %d is not accepted", body[3])
	}
	sig.hash = hash
	hashedLength := int(binary.BigEndian.Uint16(body[4:6]))
	if len(body) < 6+hashedLength+2 {
		return nodeSignature{}, errors.New("truncated signature")
	}
	sig.hashed = body[:6+hashedLength]
	createdSeen := false
	err = nodeSubpackets(body[6:6+hashedLength], func(kind byte, critical bool, data []byte) error {
		switch kind {
		case 2: // signature creation time
			if len(data) != 4 || createdSeen {
				return errors.New("malformed creation time")
			}
			createdSeen = true
			sig.created = time.Unix(int64(binary.BigEndian.Uint32(data)), 0)
		case 3: // signature expiration time
			if len(data) != 4 {
				return errors.New("malformed expiration time")
			}
			sig.expires = time.Duration(binary.BigEndian.Uint32(data)) * time.Second
		case 16: // issuer key ID
			if len(data) != 8 {
				return errors.New("malformed issuer")
			}
			sig.issuer = binary.BigEndian.Uint64(data)
		case 33: // issuer fingerprint
			if len(data) != 21 || data[0] != 4 {
				return errors.New("malformed issuer fingerprint")
			}
			sig.issuer = binary.BigEndian.Uint64(data[13:])
		default:
			if critical {
				return fmt.Errorf("unknown critical subpacket %d", kind)
			}
		}
		return nil
	})
	if err != nil {
		return nodeSignature{}, err
	}
	if !createdSeen {
		return nodeSignature{}, errors.New("the signature has no creation time")
	}
	rest := body[6+hashedLength:]
	unhashedLength := int(binary.BigEndian.Uint16(rest))
	if len(rest) < 2+unhashedLength+2 {
		return nodeSignature{}, errors.New("truncated signature")
	}
	// The unhashed area is not covered by the signature; only an issuer hint is
	// read from it, and only to name the key in a refusal.
	_ = nodeSubpackets(rest[2:2+unhashedLength], func(kind byte, _ bool, data []byte) error {
		if sig.issuer == 0 && kind == 16 && len(data) == 8 {
			sig.issuer = binary.BigEndian.Uint64(data)
		}
		return nil
	})
	rest = rest[2+unhashedLength:]
	copy(sig.left16[:], rest[:2])
	rest = rest[2:]
	switch sig.algo {
	case packet.PubKeyAlgoRSA, packet.PubKeyAlgoRSASignOnly:
		sig.algo = packet.PubKeyAlgoRSA
		if sig.rsaSig, rest, err = nodeReadMPI(rest); err != nil {
			return nodeSignature{}, err
		}
	case nodeAlgoEdDSA:
		if sig.edR, rest, err = nodeReadMPI(rest); err != nil {
			return nodeSignature{}, err
		}
		if sig.edS, rest, err = nodeReadMPI(rest); err != nil {
			return nodeSignature{}, err
		}
		if len(sig.edR) > 32 || len(sig.edS) > 32 {
			return nodeSignature{}, errors.New("malformed EdDSA signature")
		}
	default:
		return nodeSignature{}, fmt.Errorf("public key algorithm %d is not accepted", sig.algo)
	}
	if len(rest) != 0 {
		return nodeSignature{}, errors.New("trailing bytes after the signature")
	}
	return sig, nil
}

// verifyNodeReleaseSums is the one verifier of a Node.js SHASUMS256.txt: it
// returns the signer when the detached signature is valid and made by one of
// the given keys. Every failure is a nodeReleaseRefused error.
// Node.js SHASUMS256.txt dosyasının tek doğrulayıcısıdır.
func verifyNodeReleaseSums(sums, signature []byte, signers []nodeSigner, now time.Time) (nodeSigner, error) {
	sig, err := nodeParseSignature(signature)
	if err != nil {
		return nodeSigner{}, nodeReleaseFailure(nodeReleaseRefused, "the Node.js checksum list's signature is not valid: %v", err)
	}
	if sig.expires != 0 && now.After(sig.created.Add(sig.expires)) {
		return nodeSigner{}, nodeReleaseFailure(nodeReleaseRefused, "the Node.js checksum list's signature has expired")
	}
	digest := sig.hash.New()
	digest.Write(sums)
	digest.Write(sig.hashed)
	trailer := []byte{4, 0xFF, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(trailer[2:], uint32(len(sig.hashed)))
	digest.Write(trailer)
	sum := digest.Sum(nil)
	if sum[0] != sig.left16[0] || sum[1] != sig.left16[1] {
		return nodeSigner{}, nodeReleaseFailure(nodeReleaseRefused, "the Node.js checksum list does not match its signature")
	}
	for _, signer := range signers {
		if signer.algo != sig.algo {
			continue
		}
		switch sig.algo {
		case packet.PubKeyAlgoRSA:
			size := (signer.rsa.N.BitLen() + 7) / 8
			if len(sig.rsaSig) > size {
				continue
			}
			padded := make([]byte, size)
			copy(padded[size-len(sig.rsaSig):], sig.rsaSig)
			if rsa.VerifyPKCS1v15(signer.rsa, sig.hash, sum, padded) == nil {
				return signer, nil
			}
		case nodeAlgoEdDSA:
			var signed [ed25519.SignatureSize]byte
			copy(signed[32-len(sig.edR):32], sig.edR)
			copy(signed[64-len(sig.edS):], sig.edS)
			if ed25519.Verify(signer.ed25519, sum, signed[:]) {
				return signer, nil
			}
		}
	}
	for _, signer := range signers {
		if sig.issuer != 0 && signer.keyID == sig.issuer {
			return nodeSigner{}, nodeReleaseFailure(nodeReleaseRefused, "the Node.js checksum list's signature names %s's key but does not verify with it", signer.Releaser)
		}
	}
	if sig.issuer != 0 {
		return nodeSigner{}, nodeReleaseFailure(nodeReleaseRefused, "the Node.js checksum list is not signed by a Node.js releaser key this panel knows (the signature names key %016X)", sig.issuer)
	}
	return nodeSigner{}, nodeReleaseFailure(nodeReleaseRefused, "the Node.js checksum list is not signed by a Node.js releaser key this panel knows")
}

// nodeSumFor returns the SHA-256 the signed list gives for one file. A file the
// list does not name, or names twice with different sums, has none.
//
// Every line must be a checksum line (nodeSumsLine), the last one ended by a
// newline; a document with any other line is refused as a signature refusal
// before a name is looked up, so a releaser's signature over some other text
// that happens to hold such a line is not taken for a release.
func nodeSumFor(sums []byte, fileName string) (string, error) {
	body, ended := bytes.CutSuffix(sums, []byte("\n"))
	if !ended || len(body) == 0 {
		return "", nodeReleaseFailure(nodeReleaseRefused, "the signed document is not a Node.js checksum list")
	}
	lines := strings.Split(string(body), "\n")
	for _, line := range lines {
		if !nodeSumsLine.MatchString(line) {
			return "", nodeReleaseFailure(nodeReleaseRefused, "the signed document is not a Node.js checksum list: it holds a line that is not a checksum")
		}
	}
	found := ""
	for _, line := range lines {
		sum, name, _ := strings.Cut(line, "  ")
		if name != fileName {
			continue
		}
		if found != "" && found != sum {
			return "", nodeReleaseFailure(nodeReleaseUnverified, "the signed Node.js checksum list names %s twice with different checksums", fileName)
		}
		found = sum
	}
	if found == "" {
		return "", nodeReleaseFailure(nodeReleaseUnverified, "the signed Node.js checksum list does not name %s", fileName)
	}
	return found, nil
}

// nodeFetch reads one release file, at most limit bytes. A transport failure
// or an HTTP status other than 200 is nodeReleaseUnreachable; a larger file is
// not what Node.js publishes and is nodeReleaseUnverified.
func nodeFetch(ctx context.Context, client *http.Client, url string, limit int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, nodeReleaseFailure(nodeReleaseUnreachable, "%s could not be requested: %v", url, err)
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, nodeReleaseFailure(nodeReleaseUnreachable, "%s could not be fetched: %v", url, err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, nodeReleaseFailure(nodeReleaseUnreachable, "%s could not be fetched: HTTP %d", url, response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, nodeReleaseFailure(nodeReleaseUnreachable, "%s could not be fetched: %v", url, err)
	}
	if int64(len(body)) > limit {
		return nil, nodeReleaseFailure(nodeReleaseUnverified, "%s is larger than %d bytes, more than Node.js publishes", url, limit)
	}
	return body, nil
}

// nodeVerifiedSum fetches a release's SHASUMS256.txt and its signature, verifies
// the signature against the pinned keys and returns the archive's SHA-256 from
// the verified list. It is the only way a Node.js checksum is obtained.
func nodeVerifiedSum(ctx context.Context, client *http.Client, base, fileName string) (string, nodeSigner, error) {
	sums, err := nodeFetch(ctx, client, base+"/SHASUMS256.txt", nodeSumsMax)
	if err != nil {
		return "", nodeSigner{}, err
	}
	signature, err := nodeFetch(ctx, client, base+"/SHASUMS256.txt.sig", nodeSignatureMax)
	if err != nil {
		return "", nodeSigner{}, err
	}
	signers, err := nodeTrustedSigners()
	if err != nil {
		return "", nodeSigner{}, nodeReleaseFailure(nodeReleaseRefused, "the Node.js releaser keys built into this panel could not be read: %v", err)
	}
	signer, err := verifyNodeReleaseSums(sums, signature, signers, time.Now())
	if err != nil {
		return "", nodeSigner{}, err
	}
	sum, err := nodeSumFor(sums, fileName)
	if err != nil {
		return "", nodeSigner{}, err
	}
	return sum, signer, nil
}

// Releases whose signature was refused (D-054): neither downloaded again nor
// called available for a day, so a refused patch never becomes a loop of
// failing downloads. Held in memory: a panel update, which may bring a new
// releaser's key, restarts the Agent and forgets them.
// İmzası reddedilen sürümler bir gün yeniden indirilmez ve yeni diye gösterilmez.
const nodeRefusedHold = 24 * time.Hour

var nodeRefusedState = struct {
	sync.Mutex
	at map[string]time.Time
}{at: map[string]time.Time{}}

var nodeNow = time.Now

func noteNodeRefused(version string) {
	nodeRefusedState.Lock()
	defer nodeRefusedState.Unlock()
	nodeRefusedState.at[version] = nodeNow()
}

func nodeRefusedRecently(version string) bool {
	nodeRefusedState.Lock()
	defer nodeRefusedState.Unlock()
	at, ok := nodeRefusedState.at[version]
	if ok && nodeNow().Sub(at) >= nodeRefusedHold {
		delete(nodeRefusedState.at, version)
		return false
	}
	return ok
}
