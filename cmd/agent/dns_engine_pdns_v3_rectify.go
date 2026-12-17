package main

import (
	"context"
	"errors"
	"fmt"
)

// A V3 publication replaces every row of the zone (applyPDNSV3ZoneTx). For a
// signed zone that also removes what `pdnsutil zone rectify` keeps for live
// signing: the ordering names and the rows of the empty non-terminals. The
// legacy publication rectified a signed zone after its commit
// (finalizeDNSZoneSync); the V3 publication did not, so the first V3
// publication after signing (the SOA the signing request republishes) would
// have left PowerDNS proving nonexistent names from an unrectified zone. Only a
// read failure on PowerDNS's own empty non-terminal rows hid this until now
// (lab of 17 Dec 2026).
//
// A zone is signed when PowerDNS holds a key for it. An unsigned zone is not
// touched: no command runs and nothing changes on the path every zone takes.
// For a signed zone the Agent rectifies after the commit and before the cache
// purge and NOTIFY, then reads the zone back: the rows rectify adds are
// PowerDNS's bookkeeping and the zone's records must still be exactly the
// committed snapshot.
//
// V3 yayını bölgenin bütün satırlarını yeniden yazar; imzalı bölgede bu,
// rectify'ın canlı imza için tuttuklarını da siler. Eski yayın imzalı bölgeyi
// kayıttan sonra rectify ediyordu, V3 etmiyordu. Artık imzalı bölge (PowerDNS'te
// anahtarı olan) kayıttan sonra, önbellek temizliği ve NOTIFY'dan önce rectify
// edilir ve geri okunur. İmzasız bölgede hiçbir komut çalışmaz.

// pdnsV3ZoneSigned reports whether PowerDNS holds a DNSSEC key for the zone.
func pdnsV3ZoneSigned(ctx context.Context, path, domain string) (bool, error) {
	db, err := openPDNSEngineDB(path, true)
	if err != nil {
		return false, err
	}
	defer db.Close()
	var keys int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM cryptokeys c JOIN domains d ON d.id = c.domain_id
		WHERE d.name = ? COLLATE NOCASE
	`, domain).Scan(&keys); err != nil {
		return false, err
	}
	return keys > 0, nil
}

// errPDNSV3RectifiedZoneDiffers: the zone read back after rectify is not the
// committed snapshot (a real record changed, not only PowerDNS's bookkeeping).
var errPDNSV3RectifiedZoneDiffers = errors.New(
	"PowerDNS signed zone differs from the committed snapshot after rectify",
)

// rectifySignedPDNSV3Zone rectifies a signed zone after its V3 commit and
// proves the read-back with reverify. A deletion and an unsigned zone return
// at once. A key read or rectify failure is retryable (the zone's records are
// committed and rectify is idempotent); a read-back that differs is not.
func rectifySignedPDNSV3Zone(
	ctx context.Context,
	path, domain string,
	deleted bool,
	reverify func() error,
) error {
	if deleted {
		return nil
	}
	if reverify == nil {
		return errors.New("PowerDNS signed zone rectify requires a read-back proof")
	}
	signed, err := pdnsV3ZoneSigned(ctx, path, domain)
	if err != nil {
		return dnsZoneV3RecoveryPending(fmt.Errorf("read the DNSSEC keys of %s: %w", domain, err))
	}
	if !signed {
		return nil
	}
	out, err := runDNSZonePDNSUtil(
		ctx,
		[]string{"zone", "rectify", domain},
		[]string{"rectify-zone", domain},
	)
	if err != nil {
		return dnsZoneV3RecoveryPending(errors.New(dnssecCommandError(
			"rectify signed zone", out, err,
		)))
	}
	if err := reverify(); err != nil {
		return dnsZoneV3RecoveryAmbiguous(errors.Join(errPDNSV3RectifiedZoneDiffers, err))
	}
	return nil
}
