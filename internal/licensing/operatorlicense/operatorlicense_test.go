package operatorlicense

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"slices"
	"strings"
	"testing"
)

const testMachine = "0123456789abcdef0123456789abcdef"

// ServerIDVector is ServerID(testMachine). internal/licensing and
// cmd/operator-licence pin the same value in their own tests.
const ServerIDVector = "e3aac186dfddc1aef5381e595ad58bcc41d9b16f8d0d87ff953a856e014c7680"

func testServer(t *testing.T) string {
	t.Helper()
	id, err := ServerID([]byte(testMachine + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func testKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func testClaims(server string) Claims {
	return Claims{Format: Format, Product: Product, LicenseID: strings.Repeat("ab", 16), ServerID: server,
		Holder: "CelikPanel Frankfurt", IssuedAt: 1_800_000_000, ExpiresAt: 1_800_000_000 + 365*86400}
}

// signRaw signs an arbitrary payload the way Sign does, so a test can carry
// claims or fields Sign refuses.
func signRaw(priv ed25519.PrivateKey, payload []byte, message []byte) []byte {
	if message == nil {
		message = SignedMessage(payload)
	}
	b, _ := json.Marshal(Envelope{Payload: base64.StdEncoding.EncodeToString(payload),
		Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, message))})
	return b
}

func wantReason(t *testing.T, label string, err error, reason string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: accepted, want %s", label, reason)
	}
	if got := ReasonOf(err); got != reason {
		t.Fatalf("%s: reason %q, want %q (%v)", label, got, reason, err)
	}
}

func TestServerIDVectors(t *testing.T) {
	// Pinned vectors: sha256 of the domain and the 16 raw machine-id bytes.
	raw, _ := hex.DecodeString(testMachine)
	sum := sha256.Sum256(append([]byte("celikpanel-license-server-v1:"), raw...))
	for _, in := range []string{testMachine, testMachine + "\n", " " + strings.ToUpper(testMachine) + "\r\n"} {
		got, err := ServerID([]byte(in))
		if err != nil || got != hex.EncodeToString(sum[:]) {
			t.Fatalf("ServerID(%q) = %q, %v", in, got, err)
		}
	}
	if got, _ := ServerID([]byte(testMachine)); got != ServerIDVector {
		t.Fatalf("vector changed: %s", got)
	}
	for _, bad := range []string{"", "0123", strings.Repeat("0", 32), strings.Repeat("g", 32), testMachine + "00"} {
		if _, err := ServerID([]byte(bad)); err == nil {
			t.Fatalf("ServerID(%q) accepted", bad)
		}
	}
}

func TestSignAndVerifyRoundTrip(t *testing.T) {
	pub, priv := testKey(t)
	server := testServer(t)
	file, err := Sign(priv, testClaims(server))
	if err != nil {
		t.Fatal(err)
	}
	c, err := Verify(file, pub, server)
	if err != nil || c != testClaims(server) {
		t.Fatalf("Verify = %+v, %v", c, err)
	}
	// The signature covers the domain string, not the raw payload.
	var e Envelope
	_ = json.Unmarshal(file, &e)
	payload, _ := base64.StdEncoding.DecodeString(e.Payload)
	sig, _ := base64.StdEncoding.DecodeString(e.Signature)
	if ed25519.Verify(pub, payload, sig) || !ed25519.Verify(pub, append([]byte(Format+"\n"), payload...), sig) {
		t.Fatal("signature is not over the operator licence domain")
	}
}

func TestVerifyRefusals(t *testing.T) {
	pub, priv := testKey(t)
	otherPub, otherPriv := testKey(t)
	server := testServer(t)
	good := testClaims(server)
	payload, _ := json.Marshal(good)
	goodFile := signRaw(priv, payload, nil)

	with := func(edit func(m map[string]any)) []byte {
		m := map[string]any{}
		_ = json.Unmarshal(payload, &m)
		edit(m)
		b, _ := json.Marshal(m)
		return signRaw(priv, b, nil)
	}
	cases := []struct {
		name   string
		file   []byte
		key    ed25519.PublicKey
		server string
		reason string
	}{
		{"bad signature", bytes.Replace(goodFile, []byte(`"signature":"`), []byte(`"signature":"A`), 1)[:0], pub, server, ReasonMalformed},
		{"signature by another key", signRaw(otherPriv, payload, nil), pub, server, ReasonBadSignature},
		{"signature over the raw payload (receipt style)", signRaw(priv, payload, payload), pub, server, ReasonBadSignature},
		{"another server", goodFile, pub, strings.Repeat("c", 64), ReasonOtherServer},
		{"no key", goodFile, nil, server, ReasonNoKey},
		{"unknown claim", with(func(m map[string]any) { m["offline_until"] = 1 }), pub, server, ReasonMalformed},
		{"unknown format", with(func(m map[string]any) { m["format"] = "celikpanel-operator-license-v2" }), pub, server, ReasonUnknownFormat},
		{"licence service receipt format", with(func(m map[string]any) { m["format"] = "celikpanel-license-v1" }), pub, server, ReasonUnknownFormat},
		{"wrong product", with(func(m map[string]any) { m["product"] = "other" }), pub, server, ReasonMalformed},
		{"wrong type", with(func(m map[string]any) { m["issued_at"] = "1800000000" }), pub, server, ReasonMalformed},
		{"short licence id", with(func(m map[string]any) { m["license_id"] = "ab" }), pub, server, ReasonMalformed},
		{"upper-case server id", with(func(m map[string]any) { m["server_id"] = strings.ToUpper(server) }), pub, server, ReasonMalformed},
		{"empty holder", with(func(m map[string]any) { m["holder"] = "" }), pub, server, ReasonMalformed},
		{"holder too long", with(func(m map[string]any) { m["holder"] = strings.Repeat("x", 65) }), pub, server, ReasonMalformed},
		{"holder with a control character", with(func(m map[string]any) { m["holder"] = "a\nb" }), pub, server, ReasonMalformed},
		{"end before start", with(func(m map[string]any) { m["expires_at"] = good.IssuedAt - 1 }), pub, server, ReasonMalformed},
		{"end equal to start", with(func(m map[string]any) { m["expires_at"] = good.IssuedAt }), pub, server, ReasonMalformed},
		{"more than 366 days", with(func(m map[string]any) { m["expires_at"] = good.IssuedAt + 366*86400 + 1 }), pub, server, ReasonMalformed},
		{"no issue time", with(func(m map[string]any) { m["issued_at"] = 0; m["expires_at"] = 86400 }), pub, server, ReasonMalformed},
		{"trailing data in the payload", signRaw(priv, append(append([]byte{}, payload...), []byte(` {}`)...), nil), pub, server, ReasonMalformed},
		{"trailing data in the file", append(append([]byte{}, goodFile...), []byte(` {}`)...), pub, server, ReasonMalformed},
		{"unknown envelope field", bytes.Replace(goodFile, []byte(`{"payload"`), []byte(`{"activation_token":"x","payload"`), 1), pub, server, ReasonMalformed},
		{"non-strict base64 payload", bytes.Replace(goodFile, []byte(`","signature"`), []byte(`\n","signature"`), 1), pub, server, ReasonMalformed},
		{"unpadded base64 signature", bytes.Replace(goodFile, []byte(`=="}`), []byte(`"}`), 1), pub, server, ReasonMalformed},
		{"over the size limit", append(append([]byte{}, goodFile...), bytes.Repeat([]byte(" "), MaxFileSize)...), pub, server, ReasonTooLarge},
		{"not JSON", []byte("payload=x"), pub, server, ReasonMalformed},
		{"empty", nil, pub, server, ReasonMalformed},
	}
	// A flipped signature byte keeps the form and breaks only the signature.
	var e Envelope
	_ = json.Unmarshal(goodFile, &e)
	sig, _ := base64.StdEncoding.DecodeString(e.Signature)
	sig[0] ^= 1
	flipped, _ := json.Marshal(Envelope{Payload: e.Payload, Signature: base64.StdEncoding.EncodeToString(sig)})
	cases[0].file, cases[0].reason = flipped, ReasonBadSignature
	if _, err := Verify(goodFile, pub, server); err != nil {
		t.Fatalf("control file refused: %v", err)
	}
	if !bytes.Contains(goodFile, []byte(`=="}`)) {
		t.Fatal("fixture: signature base64 has no padding to remove")
	}
	for _, tc := range cases {
		_, err := Verify(tc.file, tc.key, tc.server)
		wantReason(t, tc.name, err, tc.reason)
	}
	if _, err := Verify(goodFile, otherPub, server); ReasonOf(err) != ReasonBadSignature {
		t.Fatalf("another key verified: %v", err)
	}
	for _, reason := range []string{ReasonMalformed, ReasonUnknownFormat, ReasonBadSignature, ReasonOtherServer, ReasonNoKey,
		ReasonNotRegular, ReasonNotRootOwned, ReasonWritable, ReasonTooLarge, ReasonUnreadable} {
		if !slices.Contains(Reasons, reason) {
			t.Fatalf("reason %s not in the closed list", reason)
		}
	}
	if len(Reasons) != 10 {
		t.Fatalf("closed list has %d reasons", len(Reasons))
	}
}

func TestExactly366DaysIsAccepted(t *testing.T) {
	pub, priv := testKey(t)
	server := testServer(t)
	c := testClaims(server)
	c.ExpiresAt = c.IssuedAt + MaxTermSeconds
	file, err := Sign(priv, c)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Verify(file, pub, server); err != nil {
		t.Fatal(err)
	}
	c.ExpiresAt++
	if _, err = Sign(priv, c); err == nil {
		t.Fatal("Sign accepted 366 days and a second")
	}
}

// Twisted Edwards arithmetic on edwards25519 (-x^2 + y^2 = 1 + d x^2 y^2),
// only to prove the small-order list in lowOrder is the real one.
var curveD = func() *big.Int {
	num := big.NewInt(-121665)
	den := new(big.Int).ModInverse(big.NewInt(121666), fieldPrime)
	return num.Mul(num, den).Mod(num, fieldPrime)
}()

func addPoints(x1, y1, x2, y2 *big.Int) (*big.Int, *big.Int) {
	p := fieldPrime
	x1y2 := new(big.Int).Mul(x1, y2)
	y1x2 := new(big.Int).Mul(y1, x2)
	y1y2 := new(big.Int).Mul(y1, y2)
	x1x2 := new(big.Int).Mul(x1, x2)
	dxy := new(big.Int).Mul(curveD, x1x2)
	dxy.Mul(dxy, y1y2).Mod(dxy, p)
	xNum := new(big.Int).Add(x1y2, y1x2)
	xDen := new(big.Int).Add(big.NewInt(1), dxy)
	yNum := new(big.Int).Add(y1y2, x1x2)
	yDen := new(big.Int).Sub(big.NewInt(1), dxy)
	xDen.Mod(xDen, p).ModInverse(xDen, p)
	yDen.Mod(yDen, p).ModInverse(yDen, p)
	return xNum.Mul(xNum, xDen).Mod(xNum, p), yNum.Mul(yNum, yDen).Mod(yNum, p)
}

// decodePoint returns x for y (either root), or false when y is not on the curve.
func decodePoint(y *big.Int) (*big.Int, bool) {
	p := fieldPrime
	y2 := new(big.Int).Mul(y, y)
	num := new(big.Int).Sub(y2, big.NewInt(1))
	den := new(big.Int).Mul(curveD, y2)
	den.Add(den, big.NewInt(1)).Mod(den, p)
	if den.Sign() == 0 {
		return nil, false
	}
	x2 := num.Mul(num, den.ModInverse(den, p)).Mod(num, p)
	x := new(big.Int).ModSqrt(x2, p)
	return x, x != nil
}

func TestSmallOrderListIsTheRealOne(t *testing.T) {
	minusY8 := new(big.Int).Sub(fieldPrime, y8)
	if hex.EncodeToString(reverse(minusY8.FillBytes(make([]byte, 32)))) != "c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a" {
		t.Fatal("-y8 is not the published order-8 encoding")
	}
	for _, y := range []*big.Int{big.NewInt(0), big.NewInt(1), new(big.Int).Sub(fieldPrime, big.NewInt(1)), y8, minusY8} {
		x, ok := decodePoint(y)
		if !ok {
			t.Fatalf("y=%x is not on the curve", y)
		}
		px, py := x, y
		for range 3 { // 8P
			px, py = addPoints(px, py, px, py)
		}
		if px.Sign() != 0 || py.Cmp(big.NewInt(1)) != 0 {
			t.Fatalf("y=%x does not have small order", y)
		}
	}
	// A generated key is not of small order: 8A is not the identity.
	pub, _ := testKey(t)
	if lowOrder(pub) {
		t.Fatal("a generated key reads as low order")
	}
}

func reverse(b []byte) []byte {
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return b
}

func TestParsePublicKeyFailsClosed(t *testing.T) {
	pub, _ := testKey(t)
	if key, err := ParsePublicKey(hex.EncodeToString(pub)); err != nil || !bytes.Equal(key, pub) {
		t.Fatalf("a real key was refused: %v", err)
	}
	ff := strings.Repeat("ff", 31)
	refused := map[string]string{
		"empty":                        "",
		"short":                        hex.EncodeToString(pub)[:62],
		"upper case":                   strings.ToUpper(hex.EncodeToString(pub)),
		"not hex":                      strings.Repeat("zz", 32),
		"with spaces":                  " " + hex.EncodeToString(pub)[1:],
		"all zero":                     strings.Repeat("00", 32),
		"all zero, sign bit":           strings.Repeat("00", 31) + "80",
		"identity":                     "01" + strings.Repeat("00", 31),
		"order 2":                      "ec" + ff[:60] + "7f",
		"order 8":                      "26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc05",
		"order 8, sign bit":            "26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc85",
		"order 8, negated":             "c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a",
		"non-canonical zero (p)":       "ed" + ff[:60] + "7f",
		"non-canonical one (p+1)":      "ee" + ff[:60] + "7f",
		"non-canonical one, sign bit":  "ee" + ff[:60] + "ff",
		"identity with the sign bit":   "01" + strings.Repeat("00", 30) + "80",
		"order 2 with the sign bit":    "ec" + ff[:60] + "ff",
		"non-canonical zero, sign bit": "ed" + ff[:60] + "ff",
	}
	for name, pin := range refused {
		if _, err := ParsePublicKey(pin); err == nil {
			t.Errorf("%s pin %q accepted", name, pin)
		}
	}
}

func TestSignRefusesWhatVerifyRefuses(t *testing.T) {
	_, priv := testKey(t)
	server := testServer(t)
	for name, edit := range map[string]func(*Claims){
		"holder":  func(c *Claims) { c.Holder = "" },
		"format":  func(c *Claims) { c.Format = "x" },
		"server":  func(c *Claims) { c.ServerID = "x" },
		"term":    func(c *Claims) { c.ExpiresAt = c.IssuedAt + MaxTermSeconds + 1 },
		"reverse": func(c *Claims) { c.ExpiresAt = c.IssuedAt },
	} {
		c := testClaims(server)
		edit(&c)
		if _, err := Sign(priv, c); err == nil {
			t.Errorf("Sign accepted bad %s", name)
		}
	}
	if _, err := Sign(nil, testClaims(server)); err == nil {
		t.Fatal("Sign accepted no key")
	}
}
