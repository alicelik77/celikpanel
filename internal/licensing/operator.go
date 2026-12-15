package licensing

import (
	"crypto/ed25519"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"os"

	"github.com/alicelik/celikpanel/internal/licensing/operatorlicense"
)

// OperatorPublicKeyHex is the public half of the operator licence key: a
// second Ed25519 key, separate from the licence service's PublicKeyHex, held
// offline by the owner (D-047, amendment of 15 December 2026). Empty means no
// operator licence can verify in this build; release packaging refuses an
// empty pin (make dist runs deploy/operator-pin-check).
//
// Operatör lisansı anahtarının açık yarısı: lisans hizmetinin anahtarından ayrı,
// sahibin çevrimdışı tuttuğu ikinci anahtar. Boşsa bu derlemede hiçbir operatör
// lisansı doğrulanmaz; sürüm paketleme boş anahtarı reddeder.
const OperatorPublicKeyHex = "f70b6bb3d257f991cc5f741dc9185dccfe3fcc7c9c1ccdbcf96c96031babcc8a"

// OperatorLicenseFile is where root places the operator licence. The panel
// only reads it: it never writes, moves or deletes it.
const OperatorLicenseFile = "/etc/celikpanel/operator-license.json"

// KindOperator marks a status decided by the operator licence (Status.Kind,
// administrators only).
const KindOperator = "operator"

// errOperatorLicenseActive refuses an activation while an operator licence
// opens the panel.
var errOperatorLicenseActive = errors.New("this server runs on a licence file signed for it; a licence key is not needed while that file is valid")

// OperatorKey is the pinned operator public key, or an error when this build
// carries none usable: empty, malformed, all-zero or of small order, or the
// licence service's own key (the two keys never cross).
func OperatorKey() (ed25519.PublicKey, error) {
	return operatorKeyFrom(OperatorPublicKeyHex)
}

func operatorKeyFrom(pin string) (ed25519.PublicKey, error) {
	key, err := operatorlicense.ParsePublicKey(pin)
	if err != nil {
		return nil, err
	}
	service, _ := hex.DecodeString(PublicKeyHex)
	if subtle.ConstantTimeCompare(key, service) == 1 {
		return nil, errors.New("the operator licence key must not be the licence service key")
	}
	return key, nil
}

// operatorLicense is what the operator file says at one moment.
type operatorLicense struct {
	// present: something is at OperatorLicenseFile.
	present bool
	// reason: present but not accepted (operatorlicense.Reason*); empty when
	// the file verified for this server.
	reason string
	claims operatorlicense.Claims
}

func (o operatorLicense) verified() bool { return o.present && o.reason == "" }

func (m *Manager) readOperator() operatorLicense {
	if m.operatorFile == "" {
		return operatorLicense{}
	}
	data, err := readOperatorFile(m.operatorFile, m.operatorUID)
	if errors.Is(err, os.ErrNotExist) {
		return operatorLicense{}
	}
	if err != nil {
		reason := operatorlicense.ReasonUnreadable
		var refusal *operatorlicense.Error
		if errors.As(err, &refusal) {
			reason = refusal.Reason
		}
		return operatorLicense{present: true, reason: reason}
	}
	if len(m.operatorKey) != ed25519.PublicKeySize {
		return operatorLicense{present: true, reason: operatorlicense.ReasonNoKey}
	}
	c, err := operatorlicense.Verify(data, m.operatorKey, m.server)
	if err != nil {
		return operatorLicense{present: true, reason: operatorlicense.ReasonOf(err)}
	}
	return operatorLicense{present: true, claims: c}
}

// operatorActive reports whether the operator licence opens the panel now.
func (m *Manager) operatorActive() bool {
	s, ok := m.operatorStatus(m.readOperator())
	return ok && s.CanProvision
}

// operatorStatus is the status an operator licence that verified for this
// server gives now: active, expired (to the second), or clock_behind when it
// is dated more than operatorlicense.ClockSkewSeconds after this server's clock
// or the clock was set back while the panel runs. ok is false when no verified
// file is present.
func (m *Manager) operatorStatus(o operatorLicense) (Status, bool) {
	if !o.verified() {
		return Status{}, false
	}
	c := o.claims
	now := m.clock().Unix()
	setBack := m.observeClock(now)
	s := Status{State: "active", Observation: ObservationKnown, Product: c.Product, LicenseID: c.LicenseID,
		ExpiresAt: c.ExpiresAt, OfflineUntil: c.ExpiresAt, CanProvision: true, Kind: KindOperator, Holder: c.Holder}
	switch {
	case now >= c.ExpiresAt:
		s.State, s.CanProvision = "expired", false
	case now < c.IssuedAt-operatorlicense.ClockSkewSeconds || setBack:
		s.State, s.Reason, s.Observation, s.CanProvision = "verification_unavailable", ReasonClockBehind, ObservationUnavailable, false
	default:
		s.OfflineForSeconds = c.ExpiresAt - now
	}
	return s, true
}
