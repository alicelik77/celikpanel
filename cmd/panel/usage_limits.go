package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/languages"
)

// Plan limits made real (alpha.118, D-044; owner decisions of 3 Nov 2026).
//
// Traffic: the bytes every website sends to its visitors, per calendar month
// (server time), measured from the small traffic logs nginx writes
// (traffic_collect.go). At 100% of a subscription's limit, or when the real
// total of its reseller's customers fills the reseller's pool (K2), only the
// subscription's websites show "traffic limit reached"; mail, databases and
// file access keep working. The sites open again by themselves on the 1st or
// as soon as the limit is raised. Collection runs every few minutes, so a
// site can go over its limit by what it sends in one interval; the screens
// say so.
//
// Disk: the real size of the subscription (site files, mail, databases),
// measured by the Agent at low priority (disk_usage.go). At 100% nothing new
// that grows the subscription can be created and uploads stop; the sites keep
// running. Seven days over the limit suspend the subscription with the
// alpha.117 suspension, cause "disk"; it resumes by itself when a
// measurement is under the limit, and never clears another cause.
//
// Notices at 80% and 100% (and on the disk countdown) go to the customer, its
// reseller and the administrator, in the panel and by e-mail when the
// panel's account mail is available.
//
// Trafik ve disk sınırları gerçek olur. Trafik dolunca yalnız web siteleri
// kapanır; ayın 1'inde ya da sınır yükselince kendiliğinden açılır. Disk
// dolunca yeni oluşturma ve yükleme durur; 7 gün aşımda abonelik askıya
// alınır, sınırın altına inince kendiliğinden açılır.

const (
	trafficCauseSubscription = "subscription"
	// trafficCauseNotifyOnly (alpha.128): the limit is used up on a "notify
	// only" plan; nothing closes.
	trafficCauseNotifyOnly = "notify_only"
	trafficCausePool       = "pool"

	noticeTraffic80      = "traffic_80"
	noticeTraffic100     = "traffic_100"
	noticePoolTraffic80  = "pool_traffic_80"
	noticePoolTraffic100 = "pool_traffic_100"
	noticeDisk80         = "disk_80"
	noticeDisk100        = "disk_100"
	noticeDiskCountdown  = "disk_countdown"
	noticeDiskSuspended  = "disk_suspended"

	audienceCustomer      = "customer"
	audienceReseller      = "reseller"
	audienceAdministrator = "administrator"

	// diskSuspendAfter: over the disk limit this long suspends.
	diskSuspendAfter = 7 * 24 * time.Hour
	// diskCountdownNotice: the countdown notice goes this long before.
	diskCountdownNotice = 2 * 24 * time.Hour

	mib = int64(1024 * 1024)
)

// usageNow is the clock of the limits (a test seam).
var usageNow = time.Now

// trafficPeriod is the calendar month of t in server time ("2006-01").
func trafficPeriod(t time.Time) string { return t.In(time.Local).Format("2006-01") }

// trafficMonthBounds: the first day of t's month and of the next one.
func trafficMonthBounds(t time.Time) (string, string) {
	local := t.In(time.Local)
	first := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, time.Local)
	return first.Format("2006-01-02"), first.AddDate(0, 1, 0).Format("2006-01-02")
}

// subscriptionDiskBytesSQL is the real disk use of subscription s: the last
// measurement, or (before the first one) the per-site numbers the domain
// pages cached, or 0.
const subscriptionDiskBytesSQL = `COALESCE(
	(SELECT u.web_bytes + u.mail_bytes + u.db_bytes FROM subscription_disk_usage u
	  WHERE u.subscription_id = s.id AND u.measured_at IS NOT NULL),
	(SELECT SUM(si.disk_usage_bytes) FROM sites si JOIN domains d ON si.domain_id = d.id WHERE d.subscription_id = s.id),
	0)`

// subscriptionTrafficSQL is subscription s's bytes this month (two
// arguments: the month's first day and the next month's first day).
const subscriptionTrafficSQL = `COALESCE((SELECT SUM(t.bytes_out) FROM traffic_daily t
	WHERE t.subscription_id = s.id AND t.day >= ? AND t.day < ?), 0)`

// subscriptionTrafficLimited: its websites show the traffic limit page.
func subscriptionTrafficLimited(ctx context.Context, q rowQueryer, subscriptionID int) (bool, error) {
	var wanted int
	err := q.QueryRowContext(ctx, `SELECT wanted FROM traffic_web_blocks WHERE subscription_id = ? AND period = ?`,
		subscriptionID, trafficPeriod(usageNow())).Scan(&wanted)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return wanted == 1, err
}

// subscriptionTrafficMonth is the subscription's bytes this month.
func subscriptionTrafficMonth(ctx context.Context, q rowQueryer, subscriptionID int, now time.Time) (int64, error) {
	from, to := trafficMonthBounds(now)
	var used int64
	err := q.QueryRowContext(ctx, `SELECT `+subscriptionTrafficSQL+` FROM subscriptions s WHERE s.id = ?`, from, to, subscriptionID).Scan(&used)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return used, err
}

// treeTrafficMonth is the real traffic of a reseller's whole tree this month.
func treeTrafficMonth(ctx context.Context, q rowQueryer, resellerID int, now time.Time) (int64, error) {
	from, to := trafficMonthBounds(now)
	var used int64
	err := q.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(t.bytes_out), 0) FROM traffic_daily t
		WHERE t.day >= ? AND t.day < ? AND t.subscription_id IN (`+treeSubscriptionsSQL+`)`,
		from, to, resellerID, resellerID).Scan(&used)
	return used, err
}

// trafficMeasureState is what the screens say about the measurement of a
// subscription's traffic: "measuring", "unknown" (with a reason code) or
// "none" (no website).
type trafficMeasureState struct {
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
	// LastCollected is the last successful collection (UTC), "" when none.
	LastCollected string `json:"last_collected,omitempty"`
	// CollectError is the last collection's failure, "" when it worked.
	CollectError string `json:"collect_error,omitempty"`
}

func subscriptionTrafficMeasure(ctx context.Context, q rowQueryer, subscriptionID int) (trafficMeasureState, error) {
	var state trafficMeasureState
	var last, lastErr sql.NullString
	if err := q.QueryRowContext(ctx, `SELECT last_success_at, last_error FROM traffic_collect_state WHERE id = 1`).Scan(&last, &lastErr); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return state, err
	}
	state.LastCollected, state.CollectError = last.String, lastErr.String
	rows, err := q.QueryContext(ctx, `
		SELECT d.id, COALESCE(ts.state, ''), COALESCE(ts.reason, '')
		FROM domains d JOIN sites si ON si.domain_id = d.id
		LEFT JOIN traffic_sources ts ON ts.domain_id = d.id
		WHERE d.subscription_id = ?`, subscriptionID)
	if err != nil {
		return state, err
	}
	defer rows.Close()
	sites, measuring := 0, 0
	for rows.Next() {
		var id int
		var srcState, reason string
		if err := rows.Scan(&id, &srcState, &reason); err != nil {
			return state, err
		}
		sites++
		switch srcState {
		case "measuring", "not_counted":
			measuring++
		case "":
			if state.Reason == "" {
				state.Reason = "not_collected_yet"
			}
		default:
			if state.Reason == "" || state.Reason == "not_collected_yet" {
				state.Reason = reason
			}
		}
	}
	if err := rows.Err(); err != nil {
		return state, err
	}
	switch {
	case sites == 0:
		state.State = "none"
	case measuring == sites && state.CollectError == "":
		state.State = "measuring"
	default:
		state.State = "unknown"
		if state.Reason == "" {
			state.Reason = "collection_failed"
		}
	}
	return state, nil
}

// usageRecipients: who is told about one subscription: its owner (customer
// or reseller), the owner's reseller, and every administrator.
type usageRecipient struct {
	UserID   int
	Audience string
}

func usageRecipientsFor(ctx context.Context, q sqlQueryer, subscriptionID int) ([]usageRecipient, error) {
	ownerID, resellerID, err := subscriptionOwnerChain(ctx, q, subscriptionID)
	if err != nil {
		return nil, err
	}
	var out []usageRecipient
	var ownerRole string
	_ = q.QueryRowContext(ctx, `SELECT role FROM users WHERE id = ?`, ownerID).Scan(&ownerRole)
	if ownerRole != roleAdmin {
		audience := audienceCustomer
		if ownerID == resellerID {
			audience = audienceReseller
		}
		out = append(out, usageRecipient{ownerID, audience})
	}
	if resellerID > 0 && resellerID != ownerID {
		out = append(out, usageRecipient{resellerID, audienceReseller})
	}
	admins, err := administratorIDs(ctx, q)
	if err != nil {
		return nil, err
	}
	for _, id := range admins {
		out = append(out, usageRecipient{id, audienceAdministrator})
	}
	return out, nil
}

func administratorIDs(ctx context.Context, q sqlQueryer) ([]int, error) {
	rows, err := q.QueryContext(ctx, `SELECT id FROM users WHERE role = 'admin' AND COALESCE(NULLIF(account_type, ''), 'account') = 'account' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// usageNoticeBody is the facts of one notice (no secret).
type usageNoticeBody struct {
	Subscription string `json:"subscription,omitempty"`
	Owner        string `json:"owner,omitempty"`
	Reseller     string `json:"reseller,omitempty"`
	UsedBytes    int64  `json:"used_bytes"`
	LimitBytes   int64  `json:"limit_bytes"`
	Period       string `json:"period"`
	// Cause: "subscription" or "pool" (traffic).
	Cause string `json:"cause,omitempty"`
	// SuspendOn: the day a disk suspension happens unless usage goes down.
	SuspendOn string `json:"suspend_on,omitempty"`
}

// storeUsageNotices writes one notice per recipient; one already stored for
// the same kind, subscription, reseller and period is left as it is.
func (p *Panel) storeUsageNotices(ctx context.Context, q sqlQueryer, recipients []usageRecipient, kind string, subscriptionID, resellerID int, period string, body usageNoticeBody) {
	raw, err := json.Marshal(body)
	if err != nil {
		return
	}
	for _, recipient := range recipients {
		if recipient.UserID <= 0 {
			continue
		}
		if _, err := q.ExecContext(ctx, `
			INSERT INTO usage_notices (user_id, audience, kind, subscription_id, reseller_id, period, body)
			VALUES (?, ?, ?, ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
			recipient.UserID, recipient.Audience, kind, subscriptionID, resellerID, period, string(raw)); err != nil {
			log.Printf("[usage] store notice %s for user %d: %v", kind, recipient.UserID, err)
		}
	}
}

// subscriptionNoticeNames: the subscription's name, its owner and reseller.
func subscriptionNoticeNames(ctx context.Context, q sqlQueryer, subscriptionID int) (name, owner, reseller string) {
	_ = q.QueryRowContext(ctx, `
		SELECT COALESCE(s.name, ''), COALESCE(u.username, ''), COALESCE(r.username, '')
		FROM subscriptions s JOIN users u ON u.id = s.owner_id
		LEFT JOIN users r ON r.id = u.parent_id AND r.role = 'reseller'
		WHERE s.id = ?`, subscriptionID).Scan(&name, &owner, &reseller)
	return
}

// usageFraction: used/limit in tenths of a percent band: 0 under 80%, 80, 100.
func usageLevel(used, limit int64) int {
	return usageLevelAt(used, limit, 80)
}

// usageLevelAt (alpha.128, gap G10) is usageLevel with the plan's notice
// level (50-95 percent; anything else is 80): 0 under it, 80 (the notice
// band, whatever its percent) and 100.
func usageLevelAt(used, limit int64, notifyPercent int) int {
	if limit <= 0 {
		return 0
	}
	if notifyPercent < 50 || notifyPercent > 95 {
		notifyPercent = 80
	}
	switch {
	case used >= limit:
		return 100
	case used*100 >= limit*int64(notifyPercent):
		return 80
	}
	return 0
}

// usagePercent is used/limit as a whole percent for a notice's subject.
func usagePercent(used, limit int64) int64 {
	if limit <= 0 {
		return 0
	}
	return used * 100 / limit
}

// formatMB is bytes as whole megabytes for a sentence.
func formatMB(bytes int64) string {
	return fmt.Sprintf("%d MB", bytes/mib)
}

// usageNoticeMail is a notice's mail subject and body in plain words: what
// happened, what keeps working, what to do; in the reader's language, or in
// English and Turkish when it is not known ("").
func usageNoticeMail(language, kind, audience string, body usageNoticeBody, baseURL string) (string, string) {
	// A subscription made from a ready plan is named by the plan alone.
	who := strings.TrimPrefix(body.Subscription, readyPlanNameHead)
	if body.Owner != "" && audience != audienceCustomer {
		who += " (" + body.Owner + ")"
	}
	key, text := "", "text"
	switch kind {
	case noticeTraffic80:
		key = "usage.traffic80."
	case noticeTraffic100:
		key = "usage.traffic100."
		if body.Cause == trafficCauseNotifyOnly {
			// alpha.128: a "notify only" plan keeps the websites open.
			text = "notifyOnly"
		}
	case noticePoolTraffic80:
		key, who = "usage.pool80.", body.Reseller
	case noticePoolTraffic100:
		key, who = "usage.pool100.", body.Reseller
	case noticeDisk80:
		key = "usage.disk80."
	case noticeDisk100:
		key = "usage.disk100."
		if body.SuspendOn == "" {
			// alpha.128: a "notify only" plan suspends nothing.
			text = "notifyOnly"
		}
	case noticeDiskCountdown:
		key = "usage.diskCountdown."
	case noticeDiskSuspended:
		key = "usage.diskSuspended."
	default:
		return "", ""
	}
	act := "usage.act." + usageNoticeActor(audience, body)
	if kind == noticeDiskSuspended {
		act = "usage.actSuspended." + usageNoticeActor(audience, body)
	}
	subject := letterSubject(language, who, func(language string) string {
		return languages.Text(language, key+"subject", "percent", fmt.Sprint(usagePercent(body.UsedBytes, body.LimitBytes)))
	})
	return subject, inReaderLanguage(language, "\n\n", func(language string) string {
		cause := "usage.traffic100.own"
		if body.Cause == trafficCausePool {
			cause = "usage.traffic100.pool"
		}
		return languages.Text(language, key+text, "who", who, "used", formatMB(body.UsedBytes), "limit", formatMB(body.LimitBytes),
			"cause", languages.Text(language, cause), "date", body.SuspendOn, "act", languages.Text(language, act))
	}) + "\n\n" + baseURL
}

// usageNoticeActor: who gives more room, as this reader is told (24 Dec 2026).
// A customer asks the provider. A reseller is the provider of the customers:
// for them the reseller raises the limit, but for a subscription of the
// reseller's own (its owner has no reseller above), and for the shared
// traffic pool, that is the server's administrator.
func usageNoticeActor(audience string, body usageNoticeBody) string {
	switch {
	case audience == audienceCustomer:
		return "customer"
	case audience == audienceReseller && (body.Reseller == "" || body.Cause == trafficCausePool):
		return "reseller"
	}
	return "raise"
}

// usageNoticeNeedsAction (alpha.128, G18): is this recipient the one who
// acts? The owner of a full disk frees space (or asks for more); the
// reseller or administrator raises a limit that is reached, counting down or
// suspended; the administrator raises a reseller's pool. An 80% notice, a
// traffic limit the owner can only wait out or ask about, and a pool the
// reseller cannot raise are for information.
func usageNoticeNeedsAction(kind, audience string) bool {
	switch kind {
	case noticeDisk100, noticeDiskCountdown, noticeDiskSuspended:
		return true
	case noticeTraffic100:
		return audience != audienceCustomer
	case noticePoolTraffic100:
		return audience == audienceAdministrator
	}
	return false
}

// sendPendingUsageNotices hands pending notices to the mail system, or
// records why it could not. alpha.128 (G18): the person's own choice decides
// (a notice they chose not to receive by email is recorded as no_address
// with the detail "not_wanted"; 057's states are kept), their extra address
// gets the same mail, and the administrator's extra address for account and
// usage notices gets one copy of each event.
func (p *Panel) sendPendingUsageNotices(ctx context.Context) error {
	db := p.db.GetDB()
	rows, err := db.QueryContext(ctx, `
		SELECT n.id, n.user_id, n.kind, n.audience, n.body, COALESCE(u.email, ''), COALESCE(u.language, ''),
		       n.id = (SELECT MIN(m.id) FROM usage_notices m WHERE m.kind = n.kind AND m.subscription_id = n.subscription_id
		                AND m.reseller_id = n.reseller_id AND m.period = n.period)
		FROM usage_notices n LEFT JOIN users u ON u.id = n.user_id
		WHERE n.mail_state = 'pending' ORDER BY n.id LIMIT 200`)
	if err != nil {
		return err
	}
	type pending struct {
		id, userID                  int
		kind, audience, body, email string
		language                    string
		firstOfEvent                bool
	}
	var items []pending
	for rows.Next() {
		var item pending
		if err := rows.Scan(&item.id, &item.userID, &item.kind, &item.audience, &item.body, &item.email, &item.language, &item.firstOfEvent); err != nil {
			rows.Close()
			return err
		}
		items = append(items, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(items) == 0 {
		return err
	}
	setup := p.accountMailSetup(ctx)
	mark := func(id int, state, detail string) {
		if _, err := db.ExecContext(ctx, `UPDATE usage_notices SET mail_state = ?, mail_detail = ? WHERE id = ?`, state, nullIfEmpty(detail), id); err != nil {
			log.Printf("[usage] notice %d mail state: %v", id, err)
		}
	}
	groupCopy := ""
	if setup.Available {
		groupCopy = p.adminGroupExtraEmail(ctx, notifyGroupAccount)
	}
	for _, item := range items {
		var body usageNoticeBody
		if err := json.Unmarshal([]byte(item.body), &body); err != nil {
			mark(item.id, "failed", "the notice could not be read")
			continue
		}
		if item.firstOfEvent && groupCopy != "" {
			if subject, text := usageNoticeMail("", item.kind, audienceAdministrator, body, setup.baseURL); subject != "" {
				if err := p.sendAccountMail(ctx, setup, groupCopy, accountMailContent{kind: accountMailUsageNotice, subject: subject, body: text}); err != nil {
					log.Printf("[usage] group copy of notice %d: %s", item.id, boundedAgentDiagnostic(err.Error()))
				}
			}
		}
		pref := notificationPreferenceFor(ctx, db, item.userID)
		if !pref.mailWanted(usageNoticeNeedsAction(item.kind, item.audience)) {
			mark(item.id, "no_address", "not_wanted")
			continue
		}
		if !setup.Available {
			mark(item.id, "not_available", setup.Reason)
			continue
		}
		addresses := pref.mailAddresses(item.email)
		if len(addresses) == 0 {
			mark(item.id, "no_address", "")
			continue
		}
		if subject, _ := usageNoticeMail("", item.kind, item.audience, body, setup.baseURL); subject == "" {
			mark(item.id, "failed", "unknown notice kind")
			continue
		}
		sent, failure := 0, ""
		for _, to := range addresses {
			subject, text := usageNoticeMail(letterLanguage(item.language, item.email, to), item.kind, item.audience, body, setup.baseURL)
			if err := p.sendAccountMail(ctx, setup, to, accountMailContent{kind: accountMailUsageNotice, subject: subject, body: text}); err != nil {
				failure = boundedAgentDiagnostic(err.Error())
				continue
			}
			sent++
		}
		if sent == 0 {
			mark(item.id, "failed", failure)
			continue
		}
		mark(item.id, "sent", "")
	}
	return nil
}
