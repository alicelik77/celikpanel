package main

import (
	"context"
	"database/sql"
	"errors"
)

// A disk notice is an episode's notice: "disk full, suspended on <date>
// unless usage goes under the limit". When the limit is lifted or raised, or
// a measurement is under it, the episode has ended and the notice is no
// longer true. The lab of 15 December 2026 saw the first run's notices
// ("Unlimited: disk full ... suspended on 2026-12-21") still shown to the
// customer and the administrator after the limit had been lifted: a notice
// was stored once and shown until someone marked it as seen, whatever the
// subscription's state became.
//
// usageNoticeStillTrue is read with every list of notices (the panel's
// lists poll, so a notice that ended leaves at the next read, with no
// reload). It only reads: nothing is marked as seen, so a notice of the
// same episode that becomes true again (a measurement that is partial)
// comes back with it. Traffic notices are for the month they name and stay
// as they are.
//
// Disk bildirimi bir dönemin bildirimidir. Sınır kaldırılınca ya da
// yükseltilince, ya da ölçüm sınırın altına inince dönem biter ve bildirim
// artık doğru değildir: bir sonraki okumada gösterilmez. Yalnız okur.
func usageNoticeStillTrue(ctx context.Context, q rowQueryer, kind string, subscriptionID int, period string) (bool, error) {
	switch kind {
	case noticeDisk80, noticeDisk100, noticeDiskCountdown, noticeDiskSuspended:
	default:
		return true, nil
	}
	var limitMB, used sql.NullInt64
	var state sql.NullString
	var overSince sql.NullString
	var causeDisk int
	err := q.QueryRowContext(ctx, `
		SELECT COALESCE(s.disk_quota_mb, 0), u.web_bytes + u.mail_bytes + u.db_bytes, u.state, u.over_since,
		       COALESCE(ss.cause_disk, 0)
		FROM subscriptions s
		LEFT JOIN subscription_disk_usage u ON u.subscription_id = s.id
		LEFT JOIN subscription_suspensions ss ON ss.subscription_id = s.id
		WHERE s.id = ?`, subscriptionID).Scan(&limitMB, &used, &state, &overSince, &causeDisk)
	if errors.Is(err, sql.ErrNoRows) {
		// The subscription is gone: nothing it says can still happen.
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if kind == noticeDiskSuspended {
		// "Suspended because the disk was over the limit": true while the
		// disk cause holds the suspension.
		return causeDisk == 1, nil
	}
	limit := limitMB.Int64 * mib
	if limit <= 0 {
		// The limit was lifted: nothing is counted against it.
		return false, nil
	}
	if kind == noticeDisk80 {
		_, notifyPct, _, err := subscriptionOverusePolicy(ctx, q, subscriptionID)
		if err != nil {
			return false, err
		}
		// At or over the notice level now (a full disk has its own notice
		// and keeps this one as it was).
		return used.Valid && usageLevelAt(used.Int64, limit, notifyPct) > 0, nil
	}
	// disk_100 and the countdown: this notice's episode is the one running
	// (a restarted countdown or a new episode has notices of its own), and a
	// whole measurement is not under a raised limit. A partial measurement is
	// only a lower bound, so it never ends the episode here either.
	if !overSince.Valid {
		return false, nil
	}
	started, okStarted := parseUsageTime(overSince.String)
	episode, okEpisode := parseUsageTime(period)
	if !okStarted || !okEpisode || !started.Equal(episode) {
		return false, nil
	}
	if used.Valid && used.Int64 < limit && state.String != "partial" {
		return false, nil
	}
	return true, nil
}
