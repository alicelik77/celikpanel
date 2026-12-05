package membership

// The store's doors (S2, step 2): "Buy a year" on the member's licence (an order and the
// provider's checkout), the order page the member returns to (settled by Confirm, never by
// the return address's parameters), the webhook route, and reconciliation. Nothing here
// trusts a notification's body: every state comes from Confirm against the order's stored
// expectation (the list "what the next package must respect" in PR #361).

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/payment"
)

// maxWebhookBody is the webhook route's body limit (1 MiB).
const maxWebhookBody = 1 << 20

// Payment readiness, as check-db and the pages say it (never a value).
const (
	PaymentNotSet    = "not set"
	PaymentNotUsable = "not usable"
	PaymentReady     = "set"
)

// The member-facing refusals of the payment step.
const (
	ErrPaymentNotReady    Problem = "payment_not_ready"
	ErrPaymentUnavailable Problem = "payment_unavailable"
	// A licence with an open payment page is not removed until the page is closed (F5).
	ErrRemovePaymentOpen       Problem = "remove_payment_open"
	ErrRemovePaymentCompleting Problem = "remove_payment_completing"
)

func (h *Handler) payments() *payment.Registry {
	if h.Payments != nil {
		return h.Payments
	}
	return payment.DefaultRegistry()
}

// PaymentState says whether the configured provider's credentials can be used for the
// configured charging mode: test charging accepts only the provider's test keys.
func PaymentState(registry *payment.Registry, config Config) string {
	if config.PaymentProvider == "" || strings.TrimSpace(string(config.PaymentCredentials)) == "" {
		return PaymentNotSet
	}
	provider, ok := registry.WebhookProvider(config.PaymentProvider)
	if !ok {
		return PaymentNotUsable
	}
	parsed, err := payment.ParseConfig(config.PaymentCredentials)
	if err != nil {
		return PaymentNotUsable
	}
	if config.Charging != ChargingLive && parsed.Mode() != payment.ModeTest {
		return PaymentNotUsable // test charging takes test keys only
	}
	if provider.Code() == payment.StripeCode && payment.CheckStripeConfig(parsed) != nil {
		return PaymentNotUsable
	}
	return PaymentReady
}

// Charged says whether this member buys their years (S2 review, 2 and 3): in test mode only an
// account the operator flagged. Live mode will make it every account; it is refused in this
// release, so nobody is charged then. While charging is off -- the beta -- nobody is.
func Charged(service *Service, config Config, member int64) bool {
	switch config.Charging {
	case ChargingTest:
		if !service.StoreReady() {
			return false
		}
		test, err := service.IsTestAccount(member)
		return err == nil && test
	case ChargingLive:
		// Every account, once live charging exists; refused in this release, so nobody yet.
		return false
	}
	return false
}

// chargingProvider is the provider for new orders, or the member-facing refusal.
func (x *exchange) chargingProvider(service *Service, config Config, member *Member) (payment.Provider, error) {
	switch config.Charging {
	case ChargingTest:
	case ChargingLive:
		return nil, ErrChargingLiveDisabled
	default:
		return nil, ErrChargingOff
	}
	if !service.StoreReady() {
		return nil, ErrChargingOff
	}
	if !Charged(service, config, member.ID) {
		return nil, ErrNotATestAccount
	}
	if PaymentState(x.h.payments(), config) != PaymentReady {
		x.h.log("charging is on but the payment provider's keys are not set or not usable")
		return nil, ErrPaymentNotReady
	}
	provider, _ := x.h.payments().WebhookProvider(config.PaymentProvider)
	return provider, nil
}

// buy is the "Continue to payment" form: an order (a second click returns the same one) and
// ONE checkout session for it (S2 review, 6): a later click -- another language, a changed
// address -- goes to the stored session while it is open; a session that ended closes its
// order and a new order is made. The session ends with the order (S2 review, 7).
func (x *exchange) buy(service *Service, config Config, member *Member, licenseID, lang string) (string, error) {
	provider, err := x.chargingProvider(service, config, member)
	if err != nil {
		return "", err
	}
	// Its own bucket (the reviews' list, 10): a member starts at most 20 checkouts an hour.
	if err := service.Limit("buy:"+strconv.FormatInt(member.ID, 10), 20, 3600); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for attempt := 0; attempt < 2; attempt++ {
		order, err := service.CreateOrder(member.ID, licenseID, config.Charging)
		if err != nil {
			return "", err
		}
		if order.ProviderRef != "" {
			sessions, ok := provider.(payment.Sessions)
			if !ok {
				return "", ErrPaymentUnavailable
			}
			current, err := sessions.Session(ctx, config.PaymentCredentials, order.ProviderRef)
			if err != nil {
				return "", paymentProblem(err)
			}
			switch current.Status {
			case "open":
				if strings.HasPrefix(current.URL, "https://") {
					return current.URL, nil
				}
				return "", ErrPaymentUnavailable
			case "complete":
				return strings.TrimRight(config.Origin, "/") + "/account/?action=order&id=" + order.ID + "&lang=" + lang, nil
			}
			// Expired at the provider: close this order; the next pass makes a new one.
			if err := service.ExpireOrder(order.ID, memberActor(member.ID), true); err != nil {
				return "", err
			}
			continue
		}
		// Too little time left for the provider's shortest checkout (F7): a locked renewal waits for
		// the end; any other order closes and a new one is made.
		if order.Expires-service.Now() < MinimumOrderLifetime {
			if order.Locked {
				return "", ErrBuyAfterEnd
			}
			if err := service.ExpireOrder(order.ID, memberActor(member.ID), true); err != nil {
				return "", err
			}
			continue
		}
		amount, err := payment.FromMinor(order.AmountMinor, order.Currency)
		if err != nil {
			return "", err
		}
		back := strings.TrimRight(config.Origin, "/") + "/account/?action=order&id=" + order.ID + "&lang=" + lang
		start, err := provider.StartCheckout(ctx, config.PaymentCredentials, payment.Checkout{
			LicenseID: order.LicenseID, Order: order.ID, Amount: amount, Currency: order.Currency, Period: payment.PeriodYearly,
			PayerEmail: member.Email, Language: lang, SuccessURL: back, CancelURL: back, ExpiresAt: time.Unix(order.Expires, 0),
		})
		if err != nil {
			return "", paymentProblem(err)
		}
		if !strings.HasPrefix(start.RedirectURL, "https://") {
			return "", ErrPaymentUnavailable
		}
		if err := service.AttachCheckout(order.ID, provider.Code(), start.Reference); err != nil {
			return "", err
		}
		return start.RedirectURL, nil
	}
	return "", ErrPaymentUnavailable
}

// paymentProblem turns a provider's answer into what the member is told.
func paymentProblem(err error) error {
	switch {
	case errors.Is(err, payment.ErrNotConfigured):
		return ErrPaymentNotReady
	default:
		return ErrPaymentUnavailable
	}
}

// What the order page knows about an unpaid order's checkout (fix round after the first
// test-mode trial, 3): "being confirmed" only when the provider really is confirming a payment.
const (
	CheckoutNotStarted = "not_started" // no checkout was made for the order: nothing was paid
	CheckoutOpen       = "open"        // the provider's checkout is open and unpaid (declined, or the member went back)
	CheckoutProcessing = "processing"  // the checkout is complete and the payment is being confirmed
	CheckoutUnknown    = "unknown"     // the provider could not be asked just now
)

// settle confirms an open order of this member with the provider (the return page): the
// return address's parameters are never read. A provider that cannot be asked leaves the
// order as it is; the page says so. checkout says, for an order still unpaid, what the
// provider's checkout is (one of the Checkout* values; "" once the order is no longer open).
func (x *exchange) settle(service *Service, config Config, member *Member, orderID string) (Order, string, error) {
	order, err := service.GetOrder(orderID)
	if err != nil || order.Member != member.ID {
		return Order{}, "", ErrOrderNotFound
	}
	if order.State != OrderCreated && order.State != OrderPending {
		return order, "", nil
	}
	if order.ProviderRef == "" {
		return order, CheckoutNotStarted, nil
	}
	if err := service.Limit("settle:"+orderID, 30, 60); err != nil {
		return order, CheckoutUnknown, nil // asked often enough; the page shows the stored state
	}
	provider, ok := x.h.payments().WebhookProvider(order.Provider)
	confirmer, isConfirmer := provider.(payment.Confirmer)
	if !ok || !isConfirmer || config.PaymentProvider != order.Provider {
		return order, CheckoutUnknown, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	fact, err := confirmer.Confirm(ctx, config.PaymentCredentials, order.ProviderRef, service.expected(order))
	if err != nil {
		if !errors.Is(err, payment.ErrProviderUnavailable) && !errors.Is(err, payment.ErrProviderBusy) {
			// Nothing is dropped silently (the trial, step 14: no log line, nothing listed): the
			// order is listed for the operator, as the webhook does (S2 third look, F4).
			x.h.log("the return page could not confirm a payment; the operator looks at it")
			_ = service.atomic(func(tx *sql.Tx) error {
				return service.openAttention(context.Background(), tx, order.ID, "member:return", AttentionUnconfirmed, "the return page could not confirm the payment ("+err.Error()+")")
			})
		}
		return order, CheckoutUnknown, nil
	}
	applied, err := service.ApplyFact(order.ID, order.Provider, "member:return", fact)
	if err != nil {
		x.h.log("the return page could not apply a confirmed fact; the order stays as it was")
		return order, CheckoutUnknown, nil // the page shows the stored state (S2 review, 11)
	}
	x.receipt(service, config, applied)
	if applied.State != OrderCreated && applied.State != OrderPending {
		return applied, "", nil
	}
	switch {
	case fact.Outcome == payment.OutcomeNotPaid && fact.CheckoutOpen:
		return applied, CheckoutOpen, nil
	case fact.Outcome == payment.OutcomeNotPaid && fact.Status == payment.StatusPending:
		return applied, CheckoutProcessing, nil
	}
	return applied, CheckoutUnknown, nil
}

// receipt mails the receipt when this request's ApplyFact claimed it (exactly once: the claim
// is made inside the transaction that made the order paid).
func (x *exchange) receipt(service *Service, config Config, after Order) {
	if !after.ReceiptMine {
		return
	}
	if err := service.sendReceipt(after, x.h.mail(config)); err != nil {
		x.h.log("the receipt mail could not be sent; the receipt stays on the member's page")
	}
}

// webhook is the provider's notification route: POST /account/?action=webhook&provider=CODE.
// Only providers with a webhook (never "manual"); the signature is verified on the raw
// body; an event id is recorded once, after its order was confirmed; 2xx once recorded,
// ignored or a duplicate; 5xx only when the provider could not be asked (it sends again).
func (x *exchange) webhook(service *Service, config Config, ip string, get phpVars) error {
	answer := func(status int, body string) error {
		x.w.Header().Set("Content-Type", "application/json")
		// The length is set, so the provider has the whole answer at the flush below, before
		// any mail is tried -- under serve and under CGI alike (S2 review 2, N3).
		x.w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		x.w.WriteHeader(status)
		io.WriteString(x.w, body)
		x.written = true
		return nil
	}
	if x.r.Method != http.MethodPost {
		x.w.Header().Set("Allow", "POST")
		return answer(http.StatusMethodNotAllowed, `{"error":"method_not_allowed"}`)
	}
	if err := service.Limit("webhook:"+ip, 600, 60); err != nil {
		return answer(http.StatusTooManyRequests, `{"error":"rate_limited"}`)
	}
	code := get.str("provider")
	provider, ok := x.h.payments().WebhookProvider(code)
	if !ok {
		return answer(http.StatusNotFound, `{"error":"unknown_provider"}`)
	}
	if !service.StoreReady() || config.PaymentProvider != code || PaymentState(x.h.payments(), config) != PaymentReady {
		x.h.log("webhook: the store or the provider's keys are not set up")
		return answer(http.StatusServiceUnavailable, `{"error":"service_unavailable"}`)
	}
	raw, err := io.ReadAll(io.LimitReader(x.r.Body, maxWebhookBody+1))
	if err != nil {
		return answer(http.StatusBadRequest, `{"error":"invalid_notification"}`)
	}
	if len(raw) > maxWebhookBody {
		return answer(http.StatusRequestEntityTooLarge, `{"error":"too_large"}`)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	event, err := provider.ParseNotification(ctx, config.PaymentCredentials, payment.Notification{Headers: x.r.Header, Body: raw})
	if errors.Is(err, payment.ErrUnreadableNotification) {
		// The provider really sent it, in a shape we do not read (second fix round after the
		// review, 4b). It is never only a log line (third fix round after the review, 4): every
		// such notification leaves a durable trace in the store's log, counted for the operator
		// (`orders -attention`, `check-db`: how many, when the last came, its type when it is one
		// we know; never an id or body text), also when no order can be identified; its order,
		// when one can be found, is listed for the operator, and reconciliation asks the provider
		// about it once a day until that matter is closed. The answer is 200 and the event is not
		// recorded in store_events (which is what "handled" means: EventSeen answers a duplicate
		// without looking at it): a non-2xx only makes the provider send the same body again
		// (Stripe, docs.stripe.com/webhooks "Automatic retries", read 29 November 2026: for up to
		// three days in live mode, three times over a few hours in a sandbox), which cannot read
		// any better, and shows the endpoint as failing. Because it is not recorded, a resend
		// after a fix is processed -- within the provider's limits only (the same page, "Manual
		// retries": the Dashboard's Resend works for up to 15 days after the event's creation, the
		// Stripe CLI's `stripe events resend` for up to 30 days); after that the operator's count
		// and reconciliation's daily question about a listed order are what remain.
		order, ferr := service.findOrder(code, event)
		found := ferr == nil
		if found {
			x.h.log("webhook: a verified notification in a shape we do not read; the operator is shown its order")
		} else {
			x.h.log("webhook: a verified notification in a shape we do not read, for no order we can identify; it is counted for the operator")
		}
		if aerr := service.atomic(func(tx *sql.Tx) error {
			if found {
				if err := service.openAttention(context.Background(), tx, order.ID, "provider:"+code, AttentionUnconfirmed, "a verified notification in a shape we do not read"); err != nil {
					return err
				}
			}
			return service.noteUnread(context.Background(), tx, code, event.Type, found)
		}); aerr != nil {
			return aerr
		}
		return answer(http.StatusOK, `{"received":true}`)
	}
	if err != nil {
		x.h.log("webhook: a notification that does not verify")
		return answer(http.StatusBadRequest, `{"error":"invalid_notification"}`)
	}
	if seen, err := service.EventSeen(code, event.EventID); err != nil {
		return err
	} else if seen {
		return answer(http.StatusOK, `{"received":true}`)
	}
	record := func() error {
		if _, err := service.RecordEvent(code, event.EventID, string(event.Kind), event.Reference); err != nil {
			return err
		}
		return answer(http.StatusOK, `{"received":true}`)
	}
	switch event.Kind {
	case payment.EventPayment, payment.EventRefund, payment.EventDispute:
	default: // ignored, and renewal methods (not built: they wait for the owner)
		return record()
	}
	order, err := service.findOrder(code, event)
	if errors.Is(err, ErrOrderNotFound) {
		x.h.log("webhook: a verified notification for no order of ours")
		return record()
	}
	if err != nil {
		return err
	}
	confirmer, ok := provider.(payment.Confirmer)
	if !ok {
		return record()
	}
	reference := event.Reference
	if event.Kind == payment.EventPayment && order.ProviderRef != "" && strings.HasPrefix(reference, "cs_") && reference != order.ProviderRef {
		reference = order.ProviderRef
	}
	fact, err := confirmer.Confirm(ctx, config.PaymentCredentials, reference, service.expected(order))
	if errors.Is(err, payment.ErrProviderUnavailable) || errors.Is(err, payment.ErrProviderBusy) {
		return answer(http.StatusServiceUnavailable, `{"error":"provider_unavailable"}`)
	}
	if err != nil {
		x.h.log("webhook: the provider's object is in an unexpected state; the operator looks at it")
		// Nothing is dropped silently (S2 third look, F4): the order is listed for the operator.
		if aerr := service.atomic(func(tx *sql.Tx) error {
			return service.openAttention(context.Background(), tx, order.ID, "provider:"+code, AttentionUnconfirmed, "a notification whose payment could not be confirmed ("+err.Error()+")")
		}); aerr != nil {
			return aerr
		}
		return record()
	}
	applied, err := service.ApplyFact(order.ID, code, "provider:"+code, fact)
	if errors.Is(err, ErrDisputeNotListed) {
		// An unexpected state, as above (sixth round, 8): the order is listed for the operator.
		x.h.log("webhook: the provider no longer lists a dispute the store knows open; the operator looks at it")
		if aerr := service.atomic(func(tx *sql.Tx) error {
			return service.openAttention(context.Background(), tx, order.ID, "provider:"+code, AttentionUnconfirmed, "a notification whose payment could not be confirmed ("+err.Error()+")")
		}); aerr != nil {
			return aerr
		}
		return record()
	}
	if err != nil {
		return err
	}
	// Answer first (the provider does not wait for our mail), then mail (S2 review, 11).
	if err := record(); err != nil {
		return err
	}
	if flusher, ok := x.w.(http.Flusher); ok {
		flusher.Flush()
	}
	// A member this fact froze: the checkouts still open at the provider are ended now that the
	// freeze is committed (sixth round, 6b), best effort; the daily run repeats it.
	if frozen, err := service.MemberFreeze(order.Member); err == nil && frozen != nil {
		if _, failed := service.EndFrozenCheckouts(ctx, x.h.payments(), config, "provider:"+code, order.Member); len(failed) > 0 {
			x.h.log("webhook: an open checkout of a frozen member could not be ended at the provider; reconcile tries again")
		}
	}
	x.receipt(service, config, applied)
	return nil
}

// NotificationUnread is the store log's action for a verified provider notification in a shape
// the adapter does not read (third fix round after the review, 4). Its row holds the provider as
// target, the event type in "after" only when it is one the adapter knows, and whether an order
// was identified -- never an id or body text. It does not make the event count as handled.
const NotificationUnread = "notification_unread"

func (s *Service) noteUnread(ctx context.Context, tx *sql.Tx, provider, eventType string, found bool) error {
	reason := "no order identified"
	if found {
		reason = "its order is listed for the operator"
	}
	return s.audit(ctx, tx, "provider:"+provider, NotificationUnread, "provider:"+provider, "", eventType, reason)
}

// Unread is how many verified notifications could not be read, when the last came and its type
// ("" when it was not one the adapter knows).
type Unread struct {
	Count    int
	Last     int64
	LastType string
}

// unreadNotifications counts the store log's NotificationUnread rows (also used by check-db).
func unreadNotifications(ctx context.Context, q querier) (Unread, error) {
	var u Unread
	if err := q.QueryRowContext(ctx, "SELECT COUNT(*),COALESCE(MAX(at),0) FROM store_audit WHERE action=?", NotificationUnread).Scan(&u.Count, &u.Last); err != nil || u.Count == 0 {
		return u, err
	}
	err := q.QueryRowContext(ctx, "SELECT after FROM store_audit WHERE action=? ORDER BY id DESC LIMIT 1", NotificationUnread).Scan(&u.LastType)
	return u, err
}

// UnreadNotifications is what `orders -attention` says about notifications that could not be read.
func (s *Service) UnreadNotifications() (Unread, error) {
	if !s.StoreReady() {
		return Unread{}, ErrStoreNotReady
	}
	return unreadNotifications(context.Background(), s.db)
}

// Line is the operator's sentence about them ("" when there are none).
func (u Unread) Line() string {
	if u.Count == 0 {
		return ""
	}
	kind := "of a type we do not know"
	if u.LastType != "" {
		kind = u.LastType
	}
	return strconv.Itoa(u.Count) + " verified notifications from the payment provider could not be read (the last at " +
		time.Unix(u.Last, 0).UTC().Format("2006-01-02 15:04 UTC") + ", " + kind + "); those whose order could be identified are listed with it; " +
		"none was recorded as handled, so the provider's resend is processed once the cause is fixed (Stripe: Dashboard up to 15 days, CLI up to 30 days after the event)"
}

// EventSeen reports whether a provider's notification id was recorded.
func (s *Service) EventSeen(provider, eventID string) (bool, error) {
	var n int
	err := s.db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM store_events WHERE provider=? AND event_id=?", provider, eventID).Scan(&n)
	return n == 1, err
}

// findOrder finds the order a notification hints at: by our order reference, by the
// checkout reference, or by a recorded payment.
func (s *Service) findOrder(provider string, event payment.Event) (Order, error) {
	if event.Order != "" {
		if o, err := s.GetOrder(event.Order); err == nil {
			return o, nil
		}
	}
	if event.Reference != "" {
		if o, err := s.OrderByProviderRef(provider, event.Reference); err == nil {
			return o, nil
		}
	}
	for _, id := range []string{event.PaymentIntent, event.Charge, event.Reference} {
		if id == "" {
			continue
		}
		if o, err := s.OrderByPayment(provider, id); err == nil {
			return o, nil
		}
	}
	return Order{}, ErrOrderNotFound
}

// ReconcileReport is what one reconciliation run did.
type ReconcileReport struct {
	Confirmed, Paid, Expired, Refunded, Unreachable int
	// Left is how many orders that were due are left for the next run (the cap).
	Left int
	// Failed lists orders whose confirmation or application failed for another reason than
	// the provider being unreachable (each also opens an attention entry).
	Failed []string
	// ReceiptsOwed are paid orders whose receipt mail is owed (claimed, not yet sent): the
	// command mails them and marks them sent.
	ReceiptsOwed []Order
	// Attention is what the operator must look at after the run (orders -attention).
	Attention []AttentionEntry
	// DisputeList is the operator's line about the account's dispute list (fifth round, 9) when it
	// could not be read or had more than one run reads ("" otherwise); UnknownDisputes are the
	// listed disputes whose payment is no order of ours (nobody is frozen for them).
	DisputeList     string
	UnknownDisputes []string
	// FrozenCheckoutsEnded is how many checkouts still open for frozen members this run ended at the
	// provider; FrozenCheckouts names those it could not end (tried again by the next run; sixth
	// round, 6b).
	FrozenCheckoutsEnded int
	FrozenCheckouts      []string
}

// ReconcileCap is how many orders one run asks the provider about; the rest wait for the
// next run (and the output says so).
var ReconcileCap = 200

// Reconcile is the command for a timer (`membership reconcile`). Oldest due first, at most
// ReconcileCap provider questions, one failing order never stopping the run. It asks about:
//   - open orders older than ten minutes (a lost webhook);
//   - orders that closed unpaid, once more an hour after their checkout's own end;
//   - paid orders whose payment is younger than RecheckWindow, at most once a day each;
//   - paid orders with a dispute that is not closed, whatever their age, at most once a day;
//   - paid orders with a refund in progress.
//
// It applies what it confirms, ends an unpaid order past its time (its checkout first), lists
// the receipts still owed, and answers what needs the operator.
func (s *Service) Reconcile(ctx context.Context, registry *payment.Registry, config Config, actor string) (ReconcileReport, error) {
	var report ReconcileReport
	if !s.StoreReady() {
		return report, ErrStoreNotReady
	}
	due, err := s.dueOrders()
	if err != nil {
		return report, err
	}
	provider, _ := registry.WebhookProvider(config.PaymentProvider)
	confirmer, canConfirm := provider.(payment.Confirmer)
	sessions, canExpire := provider.(payment.Sessions)
	usable := canConfirm && PaymentState(registry, config) == PaymentReady
	now := s.Now()
	asked := 0
	seen := map[string]bool{} // orders confirmed by this run
	var mine []Order          // paid by this run, their receipts claimed by it
	fail := func(o Order, what string) {
		report.Failed = append(report.Failed, o.ID+": "+what)
		// Marked checked, so it waits its turn (a day) and cannot take the cap every run; one
		// attention entry, not a new log line each run (S2 third look, F8).
		_ = s.MarkChecked(o.ID)
		_ = s.atomic(func(tx *sql.Tx) error {
			return s.openAttention(ctx, tx, o.ID, actor, AttentionUnconfirmed, "could not be settled by reconciliation")
		})
	}
	// Fifth round, 9: once a day the account's recent disputes are read in one bounded list, so a
	// dispute whose notification was lost, thin or unreadable is learnt also on an order no longer
	// asked about; its order is confirmed as a notification would have had it confirmed. Sixth round,
	// 4: the list is worked BEFORE the ordinary due orders, so the run's cap cannot starve it.
	if lister, ok := provider.(payment.DisputeLister); ok && usable {
		s.reconcileDisputes(ctx, lister, confirmer, config, actor, now, &report, &asked, &mine, seen, fail)
	}
	for _, o := range due {
		if seen[o.ID] {
			continue // confirmed by the dispute list above
		}
		if o.ProviderRef == "" || !usable || o.Provider != config.PaymentProvider {
			if (o.State == OrderCreated || o.State == OrderPending) && o.Expires <= now && o.ProviderRef == "" {
				if err := s.ExpireOrder(o.ID, actor, false); err != nil {
					fail(o, "could not close: "+err.Error())
					continue
				}
				report.Expired++
			}
			continue
		}
		if asked >= ReconcileCap {
			report.Left++
			continue
		}
		asked++
		fact, err := confirmer.Confirm(ctx, config.PaymentCredentials, o.ProviderRef, s.expected(o))
		if errors.Is(err, payment.ErrProviderUnavailable) || errors.Is(err, payment.ErrProviderBusy) || ctx.Err() != nil {
			report.Unreachable++
			continue
		}
		if err != nil {
			fail(o, "the provider's answer could not be confirmed ("+err.Error()+")")
			continue
		}
		report.Confirmed++
		seen[o.ID] = true
		if err := s.MarkChecked(o.ID); err != nil {
			fail(o, "could not record the check ("+err.Error()+")")
			continue
		}
		applied, err := s.ApplyFact(o.ID, o.Provider, actor, fact)
		if err != nil {
			fail(o, "could not apply the confirmed answer ("+err.Error()+")")
			continue
		}
		if applied.ReceiptMine {
			// This run made it paid and claimed its receipt: it goes out with this run (the
			// trial, step 9: it waited for the next run, 10 to 20 minutes later).
			mine = append(mine, applied)
		}
		_ = s.atomic(func(tx *sql.Tx) error {
			return s.closeAttention(ctx, tx, o.ID, actor, AttentionUnconfirmed, "confirmed again")
		})
		switch {
		case applied.State == OrderPaid && o.State != OrderPaid:
			report.Paid++
		case applied.State == OrderRefunded && o.State != OrderRefunded:
			report.Refunded++
		case applied.State == OrderExpired && o.State != OrderExpired:
			report.Expired++ // its checkout ended at the provider (ApplyFact closed it)
		case (applied.State == OrderCreated || applied.State == OrderPending) && applied.Expires <= now && fact.Outcome == payment.OutcomeNotPaid:
			// Its checkout is ended first, so nothing can be paid into a closed order.
			if canExpire {
				if err := sessions.ExpireSession(ctx, config.PaymentCredentials, o.ProviderRef); err != nil {
					report.Unreachable++
					continue
				}
			}
			if err := s.ExpireOrder(o.ID, actor, false); err != nil {
				fail(o, "could not close: "+err.Error())
				continue
			}
			report.Expired++
		}
	}
	// The checkouts still open for frozen members are ended at the provider, after the transactions
	// that froze them have committed (sixth round, 6b); a failure is tried again by the next run.
	if usable {
		report.FrozenCheckoutsEnded, report.FrozenCheckouts = s.EndFrozenCheckouts(ctx, registry, config, actor, 0)
	}
	// The receipts this run claimed, then those still owed from earlier (claimed more than ten
	// minutes ago by a request whose mail failed); each once.
	owed, err := s.ReceiptsOwed(600)
	if err != nil {
		return report, err
	}
	report.ReceiptsOwed = mine
	for _, o := range owed {
		fresh := true
		for _, m := range mine {
			fresh = fresh && m.ID != o.ID
		}
		if fresh {
			report.ReceiptsOwed = append(report.ReceiptsOwed, o)
		}
	}
	report.Attention, err = s.AttentionOrders()
	return report, err
}

// reconcileDisputes is the daily read of the account's disputes (fifth round, 9): those created
// since the last read (two days' margin; the first time, thirty days), at most the adapter's bound.
// Each is mapped to its order by its payment and that order is confirmed and applied; a payment of
// no order of ours is an operator line (nobody is frozen for it); a list that cannot be read is an
// operator line and changes nothing; a list longer than the bound is an operator line and is read
// again by the next run. Nothing is stored for a repeat: the facts applied are idempotent.
func (s *Service) reconcileDisputes(ctx context.Context, lister payment.DisputeLister, confirmer payment.Confirmer, config Config, actor string, now int64,
	report *ReconcileReport, asked *int, mine *[]Order, seen map[string]bool, fail func(Order, string)) {
	var last int64
	var value string
	if s.db.QueryRowContext(ctx, "SELECT value FROM store_meta WHERE key='disputes_listed'").Scan(&value) == nil {
		last, _ = strconv.ParseInt(value, 10, 64)
	}
	if last > now-86400 {
		return // read once a day
	}
	since := now - 30*86400
	if last != 0 {
		since = last - 2*86400
	}
	refs, more, err := lister.RecentDisputes(ctx, config.PaymentCredentials, time.Unix(since, 0))
	if err != nil {
		report.DisputeList = "the provider's list of disputes could not be read (" + err.Error() + "); nothing changed; the next run reads it again"
		return
	}
	// The list is marked read only when it was read completely (sixth round, 4): no more pages,
	// nothing left by the run's cap, no dispute that could not be looked up. Otherwise the next run
	// reads it again.
	complete := !more
	var lines []string
	if more {
		lines = append(lines, "the provider lists more disputes since "+time.Unix(since, 0).UTC().Format("2006-01-02")+
			" than one run reads (500); those read were confirmed; the next run reads the list again; look at the disputes in the provider's Dashboard")
	}
	defer func() { report.DisputeList = strings.Join(lines, "; ") }()
	lookupFailed := false
	for _, ref := range refs {
		// A dispute the store already knows is followed by the daily question about its order (an
		// open one) or is over: nothing new to learn from the list.
		var known int
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM store_disputes WHERE provider=? AND dispute_id=?", config.PaymentProvider, ref.ID).Scan(&known); err != nil {
			if !lookupFailed {
				lines = append(lines, "a dispute the provider lists could not be looked up in the store ("+err.Error()+"); the next run reads the list again")
			}
			complete, lookupFailed = false, true
			continue
		} else if known > 0 {
			continue
		}
		var o Order
		found := false
		for _, id := range []string{ref.PaymentIntent, ref.Charge} {
			if id == "" {
				continue
			}
			if x, err := s.OrderByPayment(config.PaymentProvider, id); err == nil {
				o, found = x, true
				break
			}
		}
		if !found {
			report.UnknownDisputes = append(report.UnknownDisputes, ref.ID)
			continue
		}
		if seen[o.ID] || o.ProviderRef == "" {
			continue
		}
		if *asked >= ReconcileCap {
			report.Left++
			complete = false // left for the next run, which reads the list again
			continue
		}
		seen[o.ID] = true
		*asked++
		fact, err := confirmer.Confirm(ctx, config.PaymentCredentials, o.ProviderRef, s.expected(o))
		if errors.Is(err, payment.ErrProviderUnavailable) || errors.Is(err, payment.ErrProviderBusy) || ctx.Err() != nil {
			report.Unreachable++
			return // read again by the next run
		}
		if err != nil {
			fail(o, "the provider's answer about its dispute could not be confirmed ("+err.Error()+")")
			continue
		}
		report.Confirmed++
		_ = s.MarkChecked(o.ID)
		applied, err := s.ApplyFact(o.ID, o.Provider, actor, fact)
		if err != nil {
			fail(o, "could not apply the confirmed answer about its dispute ("+err.Error()+")")
			continue
		}
		if applied.ReceiptMine {
			*mine = append(*mine, applied)
		}
	}
	if complete {
		_, _ = s.db.ExecContext(ctx, "INSERT INTO store_meta(key,value) VALUES('disputes_listed',?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", strconv.FormatInt(now, 10))
	}
}

// dueOrders are the orders reconciliation should ask about now, oldest first.
func (s *Service) dueOrders() ([]Order, error) {
	now := s.Now()
	rows, err := s.db.QueryContext(context.Background(), "SELECT "+orderColumns+" FROM store_orders o WHERE "+
		"(o.state IN ('created','pending') AND o.created<=? AND NOT (COALESCE(o.checked,0)>? AND EXISTS (SELECT 1 FROM store_attention a WHERE a.order_id=o.id AND a.kind='unconfirmed' AND a.state='open'))) "+
		"OR (o.state IN ('expired','failed') AND o.provider_ref IS NOT NULL AND ?>=o.expires+3600 AND COALESCE(o.checked,0)<o.expires+3600) "+
		"OR (o.state='paid' AND COALESCE(o.checked,0)<=? AND ("+
		"EXISTS (SELECT 1 FROM store_payments p WHERE p.order_id=o.id AND (p.confirmed>? OR (p.disputed=1 AND p.dispute_status NOT IN ('won','lost','warning_closed','prevented'))))"+
		" OR EXISTS (SELECT 1 FROM store_refunds r WHERE r.order_id=o.id AND r.state IN ('requested','sent')))) "+
		"OR (o.state='paid' AND EXISTS (SELECT 1 FROM store_refunds r WHERE r.order_id=o.id AND r.state IN ('requested','sent')) AND COALESCE(o.checked,0)<=?) "+
		"OR (o.state='mismatch' AND COALESCE(o.checked,0)<=? AND EXISTS (SELECT 1 FROM store_payments p WHERE p.order_id=o.id AND p.confirmed>?)) "+
		// Third fix round after the review, 4b: an order the operator was told the provider could
		// not be confirmed about (an open "unconfirmed" matter) is asked about once a day whatever
		// its age or state, until that matter is closed (by a confirmation that applies, or attend).
		"OR (o.provider_ref IS NOT NULL AND COALESCE(o.checked,0)<=? AND EXISTS (SELECT 1 FROM store_attention a WHERE a.order_id=o.id AND a.kind='unconfirmed' AND a.state='open')) "+
		// Fifth round, 2: a dispute still open on an order that is no longer "paid" (its payment went
		// back, or could not be granted) is asked about daily too, so its end -- which lifts a freeze,
		// or keeps it -- is always seen, whatever the order's age.
		"OR (o.state IN ('mismatch','refunded') AND COALESCE(o.checked,0)<=? AND EXISTS (SELECT 1 FROM store_payments p WHERE p.order_id=o.id AND p.disputed=1 AND p.dispute_status NOT IN ('','won','lost','warning_closed','prevented'))) "+
		// Seventh round, 1: a dispute the store knows as lost, on a member who is frozen, is asked about
		// daily while the freeze is open, so a later win or withdrawal is learnt even if its notification
		// is lost. Bounded by the freeze: it ends when the operator lifts it or the win is learnt.
		"OR (o.provider_ref IS NOT NULL AND COALESCE(o.checked,0)<=? AND EXISTS (SELECT 1 FROM store_disputes d WHERE d.order_id=o.id AND d.status='lost' "+
		"AND EXISTS (SELECT 1 FROM store_freezes f WHERE f.member_id=d.member_id AND f.lifted IS NULL))) "+
		"ORDER BY COALESCE(o.checked,0),o.created", now-600, now-86400, now, now-86400, now-RecheckWindow, now-3600, now-86400, now-RecheckWindow, now-86400, now-86400, now-86400)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Order
	for rows.Next() {
		o, err := scanOrder(rows.Scan)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// storePage gathers the store's facts for the signed-in member's pages.
func (x *exchange) storePage(service *Service, config Config, member *Member, licenses []License) (*storePage, error) {
	store := &storePage{charging: config.Charging, revoked: map[string]bool{}, quotes: map[string]Quote{}, paidAt: map[string]int64{}, awaiting: map[string]bool{}}
	store.charged = Charged(service, config, member.ID) // everyone else sees the beta pages (S2 review, 3)
	store.ready = store.charged && config.Charging == ChargingTest && PaymentState(x.h.payments(), config) == PaymentReady
	trialID, trialEnds, trialUsed, err := service.Trial(member.ID, config.Charging)
	if err != nil {
		return nil, err
	}
	store.trialID, store.trialEnds, store.trialUsed = trialID, trialEnds, trialUsed
	store.trialRefused = trialID != "" && service.TrialRefused(trialID)
	if store.freeze, err = service.MemberFreeze(member.ID); err != nil {
		return nil, err
	}
	orders, err := service.Orders(member.ID)
	if err != nil {
		return nil, err
	}
	store.orders = orders
	for _, o := range orders {
		if o.State == OrderPaid || o.State == OrderRefunded {
			at, err := service.PaidAt(o.ID)
			if err != nil {
				return nil, err
			}
			store.paidAt[o.ID] = at
		}
	}
	for _, l := range licenses {
		revoked, _, err := service.LicenceRevocation(l.ID)
		if err != nil {
			return nil, err
		}
		store.revoked[l.ID] = revoked
		if store.charged && !revoked {
			if store.awaiting[l.ID], err = service.AwaitingPayment(l.ID); err != nil {
				return nil, err
			}
		}
		if store.ready && !revoked {
			if q, err := service.QuoteFor(member.ID, l.ID); err == nil {
				store.quotes[l.ID] = q
			}
		}
	}
	return store, nil
}

// buyPage prepares the page before payment, or answers home with the refusal in words.
func (x *exchange) buyPage(service *Service, config Config, member *Member, licenses []License, id string, store *storePage) (string, string) {
	if _, err := x.chargingProvider(service, config, member); err != nil {
		if problem, ok := err.(Problem); ok {
			return "home", string(problem)
		}
		return "home", string(ErrPaymentUnavailable)
	}
	for i := range licenses {
		if licenses[i].ID != id {
			continue
		}
		q, err := service.QuoteFor(member.ID, id)
		if err != nil {
			if problem, ok := err.(Problem); ok {
				return "home", string(problem)
			}
			return "home", string(ErrPaymentUnavailable)
		}
		store.buy, store.quote = &licenses[i], q
		return "buy", ""
	}
	return "home", string(ErrLicenseNotFound)
}

// OperatorRefund is the operator's exceptional act (there are no refunds by policy): with a
// reason, the attempt persisted first, the provider's Refund with confirm-first, its answer
// recorded, and -- when the provider accepted -- the order confirmed again so a completed
// refund is applied at once (otherwise reconciliation completes it).
func (s *Service) OperatorRefund(ctx context.Context, registry *payment.Registry, config Config, actor, orderID, reason string) (Refund, Order, error) {
	order, err := s.GetOrder(orderID)
	if err != nil {
		return Refund{}, order, err
	}
	// Nothing is recorded as requested when nothing can be sent (S2 review, 11).
	provider, ok := registry.WebhookProvider(order.Provider)
	if strings.TrimSpace(reason) != "" && (!ok || config.PaymentProvider != order.Provider || PaymentState(registry, config) != PaymentReady || order.ProviderRef == "") {
		return Refund{}, order, ErrPaymentNotReady
	}
	r, err := s.RequestRefund(actor, orderID, reason)
	if err != nil {
		return Refund{}, order, err
	}
	answer := provider.Refund(ctx, config.PaymentCredentials, payment.RefundRequest{Reference: order.ProviderRef, Expected: order.Expected(), Attempt: r.Attempt})
	if err := s.RefundAnswered(r.ID, actor, answer); err != nil {
		return r, order, err
	}
	if answer == nil || errors.Is(answer, payment.ErrAlreadyRefunded) {
		if confirmer, ok := provider.(payment.Confirmer); ok {
			if fact, err := confirmer.Confirm(ctx, config.PaymentCredentials, order.ProviderRef, s.expected(order)); err == nil {
				if order, err = s.ApplyFact(order.ID, order.Provider, actor, fact); err != nil {
					return r, order, err
				}
			}
		}
	}
	refunds, err := s.Refunds(orderID)
	if err == nil {
		for _, x := range refunds {
			if x.ID == r.ID {
				r = x
			}
		}
	}
	return r, order, answer
}

// closeCheckout ends the provider's open session of a licence's unpaid order before the
// licence is removed (S2 third look, F5): a payment can then never arrive for a removed licence
// through a session left open. If the session cannot be ended -- the provider cannot be asked,
// or a payment is already being completed -- the removal is refused with words that say why.
func (x *exchange) closeCheckout(service *Service, config Config, member int64, licenseID string) error {
	if !service.StoreReady() {
		return nil
	}
	orders, err := service.Orders(member)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	for _, o := range orders {
		if o.LicenseID != licenseID || (o.State != OrderCreated && o.State != OrderPending) || o.ProviderRef == "" {
			continue
		}
		provider, ok := x.h.payments().WebhookProvider(o.Provider)
		sessions, canEnd := provider.(payment.Sessions)
		if !ok || !canEnd || config.PaymentProvider != o.Provider || PaymentState(x.h.payments(), config) != PaymentReady {
			return ErrRemovePaymentOpen
		}
		current, err := sessions.Session(ctx, config.PaymentCredentials, o.ProviderRef)
		if err != nil {
			return ErrRemovePaymentOpen
		}
		switch current.Status {
		case "complete":
			return ErrRemovePaymentCompleting
		case "open":
			if err := sessions.ExpireSession(ctx, config.PaymentCredentials, o.ProviderRef); err != nil {
				return ErrRemovePaymentOpen
			}
		}
	}
	return nil
}
