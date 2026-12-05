// Command membership is the Go member service (internal/membership), a port of
// portal-membership/ at parity. Entry points:
//
//	membership cgi          one request as a CGI program (also chosen automatically
//	                        when GATEWAY_INTERFACE is set; the command line is then
//	                        ignored, because a web server may pass the query string
//	                        of an "isindex" request as arguments)
//	membership serve [-listen 127.0.0.1:8379]
//	                        a loopback HTTP server: /account/ only, the TCP peer as
//	                        REMOTE_ADDR (tests; a proxy in front would need a
//	                        trusted-proxy rule that does not exist yet)
//	membership check-db     read-only counts of the live database: can every live
//	                        licence be served with the configured key?
//	membership public-key   prints license_public_key=<hex> like init.php
//	membership migrate-store -operator NAME
//	                        creates the store's tables (orders, payments, refunds, prices,
//	                        the audit log) and the licence columns they need; additive,
//	                        repeatable, never done at request time
//	membership reconcile -operator NAME
//	                        asks the payment provider about open orders older than ten
//	                        minutes and refunds in progress, applies what it confirms,
//	                        closes unpaid orders after a day, lists mismatches (a timer)
//	membership order | orders | test-account | price | extend | refund | grant | reinstate | attend
//	                        the operator's store commands; each act is written to the
//	                        store's audit log with the operator's name and a reason.
//	                        refund is an exceptional act: there are no refunds by policy
//
// The private directory is $CELIKPANEL_MEMBERSHIP_PRIVATE (an absolute path), always
// named explicitly; the program never guesses it from where it is installed. The
// service opens members.sqlite there only if it already exists with its licences
// table; otherwise every request is answered 503 and nothing is created.
//
// The service refuses to start with a signing key whose public half is not the
// pinned production key (internal/licensing.PublicKeyHex). Only a test names a
// throwaway key: -test-signing-public-key <hex> (serve, check-db, public-key) or
// CELIKPANEL_MEMBERSHIP_TEST_SIGNING_PUBLIC_KEY (cgi, set by the web server's own
// configuration). It never creates or writes a key.
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/http/cgi"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/membership"
	"github.com/alicelik/celikpanel/internal/payment"
)

const testKeyVariable = "CELIKPANEL_MEMBERSHIP_TEST_SIGNING_PUBLIC_KEY"

func main() {
	restrictUmask()
	if _, ok := os.LookupEnv("GATEWAY_INTERFACE"); ok {
		os.Exit(runCGI())
	}
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "cgi":
		os.Exit(runCGI())
	case "serve":
		os.Exit(runServe(os.Args[2:]))
	case "check-db":
		os.Exit(runCheckDB(os.Args[2:]))
	case "public-key":
		os.Exit(runPublicKey(os.Args[2:]))
	case "migrate-store":
		os.Exit(runMigrateStore(os.Args[2:]))
	case "reconcile":
		os.Exit(runReconcile(os.Args[2:]))
	case "order", "orders", "test-account", "price", "extend", "refund", "grant", "reinstate", "attend", "freeze", "unfreeze", "apply":
		os.Exit(runOperator(os.Args[1], os.Args[2:]))
	case "dispute-mode":
		// dispute-mode auto|ask -operator NAME -reason TEXT: the mode is the first word.
		args := os.Args[2:]
		if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
			args = append([]string{"-mode", args[0]}, args[1:]...)
		}
		os.Exit(runOperator("dispute-mode", args))
	}
	usage()
	os.Exit(2)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: membership cgi | serve [-listen 127.0.0.1:8379] [-test-signing-public-key HEX] | check-db [-for-php] [-test-signing-public-key HEX] | public-key [-test-signing-public-key HEX] | migrate-store -operator NAME [-test-signing-public-key HEX] | reconcile -operator NAME | order -id ORDER | orders [-pending] [-mismatch] [-attention] | test-account -operator NAME -email ADDRESS -on|-off -reason TEXT | price -operator NAME -amount 99.00 [-from YYYY-MM-DD] -reason TEXT | extend -operator NAME -licence ID -days N -reason TEXT | refund -operator NAME -order ORDER -reason TEXT | grant -operator NAME -order ORDER -reason TEXT | reinstate -operator NAME -licence ID -reason TEXT (for a revocation applied to the wrong licence or by our fault; gives no time back) | attend -operator NAME -order ORDER [-kind KIND] -reason TEXT | freeze -operator NAME -email ADDRESS -reason TEXT (every licence of the member refused to its panel; nothing bought or renewed) | unfreeze -operator NAME -email ADDRESS -reason TEXT (lifts any freeze; the disputes open now never freeze this member again) | dispute-mode auto|ask -operator NAME -reason TEXT (auto: the system acts by itself on a bank dispute; ask: it proposes) | apply -operator NAME -order ORDER -reason TEXT (carries out the order's proposal, checked again with the provider first) (each also [-test-signing-public-key HEX])")
}

// privateDir is named explicitly, never derived from where the program sits: a guess
// that pointed at the wrong folder would find no database (503) at best.
func privateDir() (string, error) {
	dir := os.Getenv("CELIKPANEL_MEMBERSHIP_PRIVATE")
	if dir == "" || !filepath.IsAbs(dir) {
		return "", errors.New("set CELIKPANEL_MEMBERSHIP_PRIVATE to the absolute path of the private directory")
	}
	return dir, nil
}

func parseTestKey(value string) (ed25519.PublicKey, error) {
	if value == "" {
		return nil, nil
	}
	key, err := hex.DecodeString(value)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, errors.New("the test signing public key must be 64 hex characters")
	}
	if hex.EncodeToString(key) == hex.EncodeToString(membership.ProductionPublicKey()) {
		return nil, errors.New("the test signing public key names the production key")
	}
	return key, nil
}

// loadChecked reads the configuration and refuses an unpinned key.
func loadChecked(testKey ed25519.PublicKey) (string, membership.Config, error) {
	dir, err := privateDir()
	if err != nil {
		return "", membership.Config{}, err
	}
	config, err := membership.LoadConfig(dir)
	if err != nil {
		return "", membership.Config{}, err
	}
	if err := membership.CheckSigningKey(config.SigningKey, testKey); err != nil {
		return "", membership.Config{}, err
	}
	return dir, config, nil
}

func logLine(line string) { fmt.Fprintln(os.Stderr, line) }

func runCGI() int {
	testKey, err := parseTestKey(os.Getenv(testKeyVariable))
	if err != nil {
		logLine("CelikPanel membership: " + err.Error())
		return 1
	}
	dir, err := privateDir()
	if err != nil {
		// The handler answers 503 for an empty directory: panels keep their receipts.
		logLine("CelikPanel membership: CELIKPANEL_MEMBERSHIP_PRIVATE is not set to an absolute path")
		dir = ""
	}
	handler := &membership.Handler{
		Private:      dir,
		AllowTestKey: testKey,
		RemoteAddr: func(*http.Request) string {
			if address, ok := os.LookupEnv("REMOTE_ADDR"); ok {
				return address
			}
			return "unknown"
		},
		QueryString: func(r *http.Request) string {
			if query, ok := os.LookupEnv("QUERY_STRING"); ok {
				return query
			}
			return r.URL.RawQuery
		},
		Log: logLine,
	}
	if err := cgi.Serve(handler); err != nil {
		logLine("CelikPanel membership: not a CGI request")
		return 1
	}
	return 0
}

func runServe(args []string) int {
	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	listen := flags.String("listen", "127.0.0.1:8379", "loopback address to listen on")
	testHex := flags.String("test-signing-public-key", "", "accept this throwaway key instead of the production key (tests)")
	if flags.Parse(args) != nil {
		return 2
	}
	testKey, err := parseTestKey(*testHex)
	if err != nil {
		logLine("membership serve: " + err.Error())
		return 2
	}
	host, _, err := net.SplitHostPort(*listen)
	if ip := net.ParseIP(host); err != nil || ip == nil || !ip.IsLoopback() {
		logLine("membership serve: listen only on a loopback address such as 127.0.0.1:8379")
		return 2
	}
	dir, config, err := loadChecked(testKey)
	if err != nil {
		logLine("membership serve: " + err.Error())
		return 1
	}
	probe, err := membership.OpenExisting(filepath.Join(dir, "members.sqlite"), config.SigningKey, nil, nil)
	if err != nil {
		logLine("membership serve: " + err.Error() + " (nothing was created)")
		return 1
	}
	probe.Close()
	handler := &membership.Handler{Private: dir, AllowTestKey: testKey, RemoteAddr: membership.PeerAddress, Log: logLine}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account/" && r.URL.Path != "/account/index.php" {
			http.NotFound(w, r)
			return
		}
		handler.ServeHTTP(w, r)
	})
	server := &http.Server{Addr: *listen, Handler: mux, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 30 * time.Second, MaxHeaderBytes: 64 << 10}
	logLine("membership serve: listening on " + *listen)
	if err := server.ListenAndServe(); err != nil {
		logLine("membership serve: " + err.Error())
		return 1
	}
	return 0
}

func runCheckDB(args []string) int {
	flags := flag.NewFlagSet("check-db", flag.ContinueOnError)
	testHex := flags.String("test-signing-public-key", "", "accept this throwaway key instead of the production key (tests)")
	forPHP := flags.Bool("for-php", false, "also check that the PHP service may serve this file (the move procedure's way back)")
	if flags.Parse(args) != nil {
		return 2
	}
	testKey, err := parseTestKey(*testHex)
	if err != nil {
		logLine("membership check-db: " + err.Error())
		return 2
	}
	dir, config, err := loadChecked(testKey)
	if err != nil {
		logLine("membership check-db: " + err.Error())
		return 1
	}
	report, err := membership.CheckDB(filepath.Join(dir, "members.sqlite"), config.SigningKey, time.Now().Unix())
	if err != nil {
		logLine("membership check-db: " + err.Error())
		return 1
	}
	report.DatabaseIsAuthority = config.DatabaseIsAuthority
	report.Charging, report.PaymentProvider = config.Charging, config.PaymentProvider
	report.Payment = membership.PaymentState(payment.DefaultRegistry(), config)
	if *forPHP && report.PHPMustNotServe() {
		// S2 review, 9: the PHP service does not read the store's "revoked" mark, and its free
		// renewal gives a year to any licence near its end; on this file it would revive a licence
		// whose payment was reversed and give a free year to one that must be paid for. Nor does it
		// read a member's freeze (fifth round): it would serve a frozen member's licences.
		report.Problems = append(report.Problems, "the store holds orders, revocations, licences issued to be paid for or frozen members: the PHP service must not serve this file")
	}
	report.Print(os.Stdout)
	if !report.OK() {
		return 1
	}
	return 0
}

func runPublicKey(args []string) int {
	flags := flag.NewFlagSet("public-key", flag.ContinueOnError)
	testHex := flags.String("test-signing-public-key", "", "accept this throwaway key instead of the production key (tests)")
	if flags.Parse(args) != nil {
		return 2
	}
	testKey, err := parseTestKey(*testHex)
	if err != nil {
		logLine("membership public-key: " + err.Error())
		return 2
	}
	dir, err := privateDir()
	if err != nil {
		logLine("membership public-key: " + err.Error())
		return 1
	}
	config, err := membership.LoadConfig(dir)
	if err != nil {
		logLine("membership public-key: " + err.Error())
		return 1
	}
	public, err := membership.PublicHalf(config.SigningKey)
	if err != nil {
		logLine("membership public-key: " + err.Error())
		return 1
	}
	fmt.Println("license_public_key=" + hex.EncodeToString(public))
	if err := membership.CheckSigningKey(config.SigningKey, testKey); err != nil {
		logLine("membership public-key: " + err.Error())
		return 1
	}
	return 0
}

func runMigrateStore(args []string) int {
	flags := flag.NewFlagSet("migrate-store", flag.ContinueOnError)
	testHex := flags.String("test-signing-public-key", "", "accept this throwaway key instead of the production key (tests)")
	operator := flags.String("operator", "", "who runs it (written to the store's audit log)")
	if flags.Parse(args) != nil || *operator == "" {
		logLine("membership migrate-store: name the operator: -operator NAME")
		return 2
	}
	testKey, err := parseTestKey(*testHex)
	if err != nil {
		logLine("membership migrate-store: " + err.Error())
		return 2
	}
	dir, config, err := loadChecked(testKey)
	if err != nil {
		logLine("membership migrate-store: " + err.Error())
		return 1
	}
	service, err := membership.OpenExisting(filepath.Join(dir, "members.sqlite"), config.SigningKey, nil, nil)
	if err != nil {
		logLine("membership migrate-store: " + err.Error())
		return 1
	}
	defer service.Close()
	if err := service.MigrateStore("operator:" + *operator); err != nil {
		logLine("membership migrate-store: " + err.Error())
		return 1
	}
	fmt.Printf("store version %d is ready\n", membership.StoreVersion)
	return 0
}

func runReconcile(args []string) int {
	flags := flag.NewFlagSet("reconcile", flag.ContinueOnError)
	testHex := flags.String("test-signing-public-key", "", "accept this throwaway key instead of the production key (tests)")
	operator := flags.String("operator", "", "who runs it (written to the store's audit log)")
	if flags.Parse(args) != nil || *operator == "" {
		logLine("membership reconcile: name the operator: -operator NAME")
		return 2
	}
	testKey, err := parseTestKey(*testHex)
	if err != nil {
		logLine("membership reconcile: " + err.Error())
		return 2
	}
	dir, config, err := loadChecked(testKey)
	if err != nil {
		logLine("membership reconcile: " + err.Error())
		return 1
	}
	service, err := membership.OpenExisting(filepath.Join(dir, "members.sqlite"), config.SigningKey, nil, nil)
	if err != nil {
		logLine("membership reconcile: " + err.Error())
		return 1
	}
	defer service.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	report, err := service.Reconcile(ctx, payment.DefaultRegistry(), config, "reconcile:"+*operator)
	if err != nil {
		logLine("membership reconcile: " + err.Error())
		return 1
	}
	fmt.Printf("confirmed %d, paid %d, closed unpaid %d, refunded %d, provider not reachable %d, left for the next run %d\n",
		report.Confirmed, report.Paid, report.Expired, report.Refunded, report.Unreachable, report.Left)
	for _, failed := range report.Failed {
		fmt.Printf("could not settle: order %s\n", failed)
	}
	if report.DisputeList != "" {
		fmt.Println("for the operator: " + report.DisputeList)
	}
	if report.FrozenCheckoutsEnded > 0 {
		fmt.Printf("%d open checkouts of frozen members ended at the provider\n", report.FrozenCheckoutsEnded)
	}
	for _, line := range report.FrozenCheckouts {
		fmt.Printf("for the operator: an open checkout of a frozen member could not be ended (order %s); the next run tries again\n", line)
	}
	for _, id := range report.UnknownDisputes {
		fmt.Printf("for the operator: dispute %s at the provider is for a payment of no order of ours; nobody was frozen; look at it in the provider's Dashboard\n", id)
	}
	send := membership.ConfigMailer(config)
	for _, o := range report.ReceiptsOwed {
		if err := service.SendReceipt(o, send); err != nil {
			fmt.Printf("receipt mail for order %s could not be sent; it stays owed and is tried again on the next run\n", o.ID)
		}
	}
	printAttention(service, report.Attention)
	return 0
}

// runOperator is the operator's store commands. Reading commands need no name; acts need the
// operator's name and a reason, both written to the audit log.
func runOperator(command string, args []string) int {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	testHex := flags.String("test-signing-public-key", "", "accept this throwaway key instead of the production key (tests)")
	operator := flags.String("operator", "", "who acts (written to the audit log)")
	reason := flags.String("reason", "", "why (written to the audit log)")
	id := flags.String("id", "", "the order")
	orderID := flags.String("order", "", "the order")
	email := flags.String("email", "", "the member's e-mail address")
	on := flags.Bool("on", false, "flag as a test account")
	off := flags.Bool("off", false, "remove the test-account flag")
	pending := flags.Bool("pending", false, "only orders still open")
	mismatch := flags.Bool("mismatch", false, "only orders that did not match")
	attention := flags.Bool("attention", false, "what the operator must look at")
	amount := flags.String("amount", "", "the price, e.g. 99.00")
	from := flags.String("from", "", "the day the price applies from (UTC, YYYY-MM-DD; default now)")
	licence := flags.String("licence", "", "the licence id")
	days := flags.Int("days", 0, "days to add")
	kind := flags.String("kind", "", "attend: only this kind of matter (default: all of the order's)")
	mode := flags.String("mode", "", "dispute-mode: auto or ask")
	if flags.Parse(args) != nil {
		return 2
	}
	acts := command != "order" && command != "orders"
	if acts && (*operator == "" || strings.TrimSpace(*reason) == "") {
		logLine("membership " + command + ": name the operator and the reason: -operator NAME -reason TEXT")
		return 2
	}
	testKey, err := parseTestKey(*testHex)
	if err != nil {
		logLine("membership " + command + ": " + err.Error())
		return 2
	}
	dir, config, err := loadChecked(testKey)
	if err != nil {
		logLine("membership " + command + ": " + err.Error())
		return 1
	}
	service, err := membership.OpenExisting(filepath.Join(dir, "members.sqlite"), config.SigningKey, nil, nil)
	if err != nil {
		logLine("membership " + command + ": " + err.Error())
		return 1
	}
	defer service.Close()
	if !service.StoreReady() {
		logLine("membership " + command + ": the store is not set up (membership migrate-store)")
		return 1
	}
	actor := "operator:" + *operator
	fail := func(err error) int {
		logLine("membership " + command + ": " + err.Error())
		return 1
	}
	switch command {
	case "order":
		o, err := service.GetOrder(*id)
		if err != nil {
			return fail(err)
		}
		printOrder(o)
		paid, _ := service.PaidAt(o.ID)
		fmt.Printf("payment confirmed at: %s\n", when(paid))
		refunds, _ := service.Refunds(o.ID)
		for _, r := range refunds {
			fmt.Printf("refund attempt %d: %s (%s)\n", r.Attempt, r.State, r.Outcome)
		}
		lines, _ := service.Audit(o.ID)
		for _, l := range lines {
			fmt.Printf("log %s %s %s: %s -> %s %s\n", when(l.At), l.Actor, l.Action, l.Before, l.After, l.Why)
		}
	case "orders":
		if *attention {
			list, err := service.AttentionOrders()
			if err != nil {
				return fail(err)
			}
			printAttention(service, list)
			return 0
		}
		orders, err := service.Orders(0)
		if err != nil {
			return fail(err)
		}
		for _, o := range orders {
			open := o.State == membership.OrderCreated || o.State == membership.OrderPending
			if (*pending && !open) || (*mismatch && o.State != membership.OrderMismatch) || *attention {
				continue
			}
			printOrder(o)
		}
	case "test-account":
		member, err := service.MemberIDByEmail(*email)
		if err != nil || member == 0 || *on == *off {
			return fail(errors.New("name one member by -email and one of -on or -off"))
		}
		if err := service.SetTestAccount(actor, *reason, member, *on); err != nil {
			return fail(err)
		}
		fmt.Printf("member %d: test account %v\n", member, *on)
	case "price":
		minor, err := payment.ToMinor(*amount, "USD")
		if err != nil {
			return fail(errors.New("give the price as -amount 99.00"))
		}
		at := time.Now().Unix()
		if *from != "" {
			day, err := time.Parse("2006-01-02", *from)
			if err != nil {
				return fail(errors.New("give the day as -from YYYY-MM-DD"))
			}
			at = day.Unix()
		}
		if err := service.SetPrice(actor, *reason, "USD", minor, at); err != nil {
			return fail(err)
		}
		fmt.Printf("price %s USD from %s\n", *amount, when(at))
	case "extend":
		if err := service.ExtendByHand(actor, *reason, *licence, *days); err != nil {
			return fail(err)
		}
		fmt.Printf("licence %s extended by %d days\n", *licence, *days)
	case "grant":
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		o, err := service.GrantOrder(ctx, payment.DefaultRegistry(), config, actor, *orderID, *reason)
		if err != nil {
			return fail(err)
		}
		fmt.Printf("order %s granted: licence %s runs until %s\n", o.ID, o.LicenseID, when(o.GrantedTo))
		if o.ReceiptMine {
			if err := service.SendReceipt(o, membership.ConfigMailer(config)); err != nil {
				fmt.Println("the receipt mail could not be sent; it stays owed and reconcile tries again")
			}
		}
	case "reinstate":
		if err := service.Reinstate(actor, *licence, *reason); err != nil {
			return fail(err)
		}
		fmt.Printf("licence %s reinstated without the reversed year (no time is given back; a gift is extend); its server activates its key again\n", *licence)
	case "freeze", "unfreeze":
		member, err := service.MemberIDByEmail(*email)
		if err != nil || member == 0 {
			return fail(errors.New("name one member by -email"))
		}
		if command == "freeze" {
			if err := service.FreezeByHand(actor, *reason, member); err != nil {
				return fail(err)
			}
			fmt.Printf("member %d frozen by the operator: every licence of the member is refused to its panel and nothing can be bought or renewed until membership unfreeze; the licences' dates are unchanged and the servers keep running\n", member)
			// The member's checkouts still open at the provider are ended now (sixth round, 6b).
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			ended, failed := service.EndFrozenCheckouts(ctx, payment.DefaultRegistry(), config, actor, member)
			if ended > 0 {
				fmt.Printf("%d open checkouts of the member ended at the provider\n", ended)
			}
			for _, line := range failed {
				fmt.Printf("for the operator: an open checkout could not be ended now (order %s); membership reconcile tries again\n", line)
			}
			return 0
		}
		if err := service.Unfreeze(actor, *reason, member); err != nil {
			return fail(err)
		}
		fmt.Printf("member %d unfrozen: each panel gets its licence again at its next check; the disputes open now never freeze this member again, a new one does\n", member)
	case "dispute-mode":
		if err := service.SetDisputeMode(actor, *mode, *reason); err != nil {
			if errors.Is(err, membership.ErrInvalidRequest) {
				return fail(errors.New("say auto or ask: membership dispute-mode auto|ask -operator NAME -reason TEXT"))
			}
			return fail(err)
		}
		fmt.Println(membership.DisputeModeLine(*mode) + "; nothing that already happened changes: proposals stay proposals, freezes stay")
	case "apply":
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		words, err := service.ApplyProposal(ctx, payment.DefaultRegistry(), config, actor, *orderID, *reason)
		if err != nil {
			return fail(err)
		}
		fmt.Printf("order %s: applied: %s\n", *orderID, words)
	case "attend":
		n, err := service.Attend(actor, *orderID, *kind, *reason)
		if err != nil {
			return fail(err)
		}
		fmt.Printf("%d matters of order %s closed\n", n, *orderID)
	case "refund":
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		r, o, err := service.OperatorRefund(ctx, payment.DefaultRegistry(), config, actor, *orderID, *reason)
		if errors.Is(err, membership.ErrPaymentNotReady) {
			return fail(errors.New("the payment provider's keys are not set or not usable: nothing was sent"))
		}
		// The attempt's line only when an attempt was made (the trial, step 15: a refused second
		// refund printed "refund attempt 0:  (); order refunded" before its refusal).
		if r.ID != 0 {
			fmt.Printf("refund attempt %d: %s (%s); order %s\n", r.Attempt, r.State, r.Outcome, o.State)
		}
		if errors.Is(err, membership.ErrRefundNotPossible) {
			// The real reason (second fix round after the review, 7): a paid order whose earlier
			// attempt got a final answer says that answer, not "has no refund to make".
			if o.State == membership.OrderPaid {
				if refunds, rerr := service.Refunds(o.ID); rerr == nil {
					for i := len(refunds) - 1; i >= 0; i-- {
						if refunds[i].State == "final" {
							return fail(fmt.Errorf("refund_not_possible: order %s is paid; its refund attempt %d got a final answer from the provider (%s); nothing was sent",
								o.ID, refunds[i].Attempt, refunds[i].Outcome))
						}
					}
				}
			}
			// An order that could not be granted (mismatch) whose money arrived (third fix round after
			// the review, 7d): the store knows, and says so and what can be done.
			// `membership grant` is named only when a grant can work (fourth fix round, 4a).
			if o.State == membership.OrderMismatch {
				if arrived, aerr := service.PaymentArrived(o.ID); aerr == nil && arrived {
					way := "refund it in the provider's Dashboard, which settles the order"
					if grantable, gerr := service.GrantCanWork(o); gerr == nil && grantable {
						way = "grant it (membership grant) or " + way
					}
					return fail(errors.New("refund_not_possible: order " + o.ID + " could not be granted (not matched), but its payment arrived at the provider; " +
						"membership refund works only for a paid order: " + way + "; nothing was sent"))
				}
			}
			return fail(errors.New("refund_not_possible: order " + o.ID + " is " + o.State + " and has no refund to make; nothing was sent"))
		}
		if err != nil {
			return fail(err)
		}
	}
	return 0
}

func when(at int64) string {
	if at == 0 {
		return "-"
	}
	return time.Unix(at, 0).UTC().Format("2006-01-02 15:04 UTC")
}

func printOrder(o membership.Order) {
	mode := "test"
	if o.Live {
		mode = "live"
	}
	fmt.Printf("order %s: %s, licence %s, member %d, %d %s %s, %s, created %s", o.ID, o.Kind, o.LicenseID, o.Member, o.AmountMinor, o.Currency, mode, o.State, when(o.Created))
	if o.GrantedFrom != 0 {
		fmt.Printf(", term %s to %s", when(o.GrantedFrom), when(o.GrantedTo))
	}
	fmt.Println()
}

// printAttention lists the open matters, oldest first, with their age, then the provider's
// notifications that could not be read (third fix round after the review, 4).
func printAttention(service *membership.Service, list []membership.AttentionEntry) {
	now := time.Now().Unix()
	if mode, err := service.DisputeMode(); err == nil {
		fmt.Println("for the operator: " + membership.DisputeModeLine(mode))
	}
	for _, a := range list {
		fmt.Printf("for the operator: order %s (%s), %s, open %d days: %s\n", a.Order.ID, a.Order.State, a.Kind, (now-a.Opened)/86400, a.Detail)
	}
	if freezes, err := service.Freezes(); err != nil {
		fmt.Printf("for the operator: the frozen members cannot be listed (%v)\n", err)
	} else {
		for _, f := range freezes {
			fmt.Println("for the operator: " + f.Line())
		}
	}
	if unread, err := service.UnreadNotifications(); err != nil {
		fmt.Printf("for the operator: the notifications that could not be read cannot be counted (%v)\n", err)
	} else if line := unread.Line(); line != "" {
		fmt.Println("for the operator: " + line)
	}
}
