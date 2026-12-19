package services

import (
	"bytes"
	"crypto/sha3"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
)

// Fix round 1 (review B, S1): Apache's TLS library loads and serves an
// Ed448 pair (measured by review B with OpenSSL 3.5.10), while Go's TLS
// package cannot read an Ed448 key, so the check refused a pair Apache
// serves. Here an Ed448 key is matched to its certificate the way the
// library matches it: the public key is derived from the key's seed (RFC
// 8032, section 5.2.5) and compared with the certificate's. Nothing is
// signed; the derivation only reads the key file the configuration names.
//
// Ed448 çifti Apache'nin TLS kitaplığınca sunulur; anahtar, sertifikadaki
// açık anahtarla karşılaştırılır.

var oidEd448 = asn1.ObjectIdentifier{1, 3, 101, 113}

// errEd448Mismatch is the loader's own wording for a pair that does not
// match, so siteKeyPairKind names it as such.
var errEd448Mismatch = errors.New("tls: private key does not match public key (Ed448)")

// apacheEd448Certificate: the certificate file's first certificate has an
// Ed448 key; its public key bytes.
func apacheEd448Certificate(certPath string) ([]byte, bool) {
	data, err := os.ReadFile(certPath)
	if err != nil {
		return nil, false
	}
	for {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			return nil, false
		}
		if block.Type != "CERTIFICATE" && block.Type != "TRUSTED CERTIFICATE" {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, false
		}
		var spki struct {
			Algorithm pkix.AlgorithmIdentifier
			PublicKey asn1.BitString
		}
		if rest, err := asn1.Unmarshal(cert.RawSubjectPublicKeyInfo, &spki); err != nil || len(rest) > 0 ||
			!spki.Algorithm.Algorithm.Equal(oidEd448) || len(spki.PublicKey.Bytes) != 57 || spki.PublicKey.BitLength != 57*8 {
			return nil, false
		}
		return spki.PublicKey.Bytes, true
	}
}

// apacheEd448KeyMatches reads the key file's first PRIVATE KEY block
// (PKCS #8) as an Ed448 key and says whether its public key is want; any
// other key is an error (not an Ed448 key: it cannot be the certificate's).
func apacheEd448KeyMatches(keyPath string, want []byte) error {
	data, err := os.ReadFile(keyPath)
	if err != nil {
		return err
	}
	for {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			return errors.New("tls: failed to find any PEM data in key input")
		}
		if block.Type != "PRIVATE KEY" {
			continue
		}
		var key struct {
			Version    int
			Algorithm  pkix.AlgorithmIdentifier
			PrivateKey []byte
			Attributes asn1.RawValue `asn1:"optional,tag:0"`
			PublicKey  asn1.RawValue `asn1:"optional,tag:1"`
		}
		if rest, err := asn1.Unmarshal(block.Bytes, &key); err != nil || len(rest) > 0 || !key.Algorithm.Algorithm.Equal(oidEd448) {
			return errEd448Mismatch
		}
		var seed []byte
		if rest, err := asn1.Unmarshal(key.PrivateKey, &seed); err != nil || len(rest) > 0 || len(seed) != 57 {
			return errEd448Mismatch
		}
		if !bytes.Equal(ed448PublicKey(seed), want) {
			return errEd448Mismatch
		}
		return nil
	}
}

// Edwards448 (RFC 8032, section 5.2): x^2 + y^2 = 1 + d*x^2*y^2 over
// p = 2^448 - 2^224 - 1, d = -39081.
var (
	ed448P  = new(big.Int).Sub(new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 448), new(big.Int).Lsh(big.NewInt(1), 224)), big.NewInt(1))
	ed448D  = new(big.Int).Sub(ed448P, big.NewInt(39081))
	ed448Bx = ed448Decimal("224580040295924300187604334099896036246789641632564134246125461686950415467406032909029192869357953282578032075146446173674602635247710")
	ed448By = ed448Decimal("298819210078481492676017930443930673437544040154080242095928241372331506189835876003536878655418784733982303233503462500531545062832660")
)

func ed448Decimal(s string) *big.Int {
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic("ed448 constant")
	}
	return v
}

// ed448Add adds two points in affine coordinates; the formula is complete
// on this curve (d is not a square), so doubling uses it too.
func ed448Add(x1, y1, x2, y2 *big.Int) (*big.Int, *big.Int) {
	p := ed448P
	x1y2 := new(big.Int).Mul(x1, y2)
	y1x2 := new(big.Int).Mul(y1, x2)
	x1x2 := new(big.Int).Mul(x1, x2)
	y1y2 := new(big.Int).Mul(y1, y2)
	dxy := new(big.Int).Mul(ed448D, new(big.Int).Mod(new(big.Int).Mul(x1x2, y1y2), p))
	dxy.Mod(dxy, p)
	xDen := new(big.Int).Add(big.NewInt(1), dxy)
	yDen := new(big.Int).Sub(big.NewInt(1), dxy)
	xDen.Mod(xDen, p).ModInverse(xDen, p)
	yDen.Mod(yDen, p).ModInverse(yDen, p)
	x3 := new(big.Int).Add(x1y2, y1x2)
	x3.Mul(x3.Mod(x3, p), xDen).Mod(x3, p)
	y3 := new(big.Int).Sub(y1y2, x1x2)
	y3.Mul(y3.Mod(y3, p), yDen).Mod(y3, p)
	return x3, y3
}

// ed448PublicKey derives the 57-byte public key of a 57-byte seed (RFC
// 8032, section 5.2.5).
func ed448PublicKey(seed []byte) []byte {
	h := sha3.SumSHAKE256(seed, 114)
	s := make([]byte, 57)
	copy(s, h[:57])
	s[0] &= 0xFC
	s[55] |= 0x80
	s[56] = 0
	// The scalar is little-endian.
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	scalar := new(big.Int).SetBytes(s)
	x, y := big.NewInt(0), big.NewInt(1)
	for i := scalar.BitLen() - 1; i >= 0; i-- {
		x, y = ed448Add(x, y, x, y)
		if scalar.Bit(i) == 1 {
			x, y = ed448Add(x, y, ed448Bx, ed448By)
		}
	}
	out := make([]byte, 57)
	y.FillBytes(out[1:])
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	out[56] |= byte(x.Bit(0)) << 7
	return out
}
