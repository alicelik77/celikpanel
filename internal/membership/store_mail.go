package membership

// The receipt mail (S2): claimed once when an order becomes paid (owed), sent by the request
// that claimed it, and retried by reconciliation until it went (sent), so at most one mail goes
// per order unless sending fails after the server accepted it; to the member's verified
// address only, through the existing mail code. It names what was paid, when, for which
// licence and term, says it is not a tax invoice, and carries no secret and no provider
// identifier beyond our order number. There is no refund mail: there are no refunds.

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// VerifiedEmail is a member's address if it is verified ("" otherwise).
func (s *Service) VerifiedEmail(member int64) (string, error) {
	var email string
	err := s.db.QueryRowContext(context.Background(), "SELECT email FROM members WHERE id=? AND verified=1", member).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return email, err
}

// ReceiptMail is the subject and body of an order's receipt, bilingual. Its Turkish is real
// Turkish (fix round after the first test-mode trial, 7: the text had been written without
// diacritics, like the verification and reset mails ported from PHP, whose words stay PHP's).
// The mail is UTF-8 with a quoted-printable body (Mailer.message), so nothing is lost on the way.
func ReceiptMail(o Order, paidAt int64) (string, string) {
	what := "First year / İlk yıl"
	if o.Kind == KindRenewal {
		what = "Renewal / Yenileme"
	}
	var b strings.Builder
	b.WriteString("CelikPanel\n\nPayment received / Ödeme alındı\n\n")
	b.WriteString("Order / Sipariş: " + o.ID + "\n")
	b.WriteString("Amount / Tutar: " + money(o.AmountMinor, o.Currency) + "\n")
	b.WriteString("License / Lisans: ..." + o.LicenseID[len(o.LicenseID)-8:] + "\n")
	b.WriteString("For / Ne için: " + what + ", " + day(o.GrantedFrom) + " - " + day(o.GrantedTo) + " (UTC)\n")
	b.WriteString("Paid on / Ödeme tarihi (UTC): " + day(paidAt) + "\n\n")
	if !o.Live {
		b.WriteString("Test mode: no real money was taken. / Deneme kipi: gerçek para alınmadı.\n")
	}
	b.WriteString("This receipt is not a tax invoice. / Bu makbuz bir vergi faturası değildir.\n")
	return "CelikPanel receipt / Makbuz " + o.ID, b.String()
}

// sendReceipt mails the receipt of an order that has just become paid. A mail that cannot
// be sent changes nothing on the order; the receipt stays on the member's page.
func (s *Service) sendReceipt(o Order, send func(to, subject, body string) error) error {
	if o.State != OrderPaid || send == nil {
		return nil
	}
	email, err := s.VerifiedEmail(o.Member)
	if err != nil || email == "" {
		return err
	}
	paidAt, err := s.PaidAt(o.ID)
	if err != nil {
		return err
	}
	subject, body := ReceiptMail(o, paidAt)
	if err := send(email, subject, body); err != nil {
		return err // still owed: reconciliation tries again
	}
	_, err = s.db.ExecContext(context.Background(), "UPDATE store_orders SET receipt_sent=? WHERE id=? AND receipt_sent IS NULL", s.Now(), o.ID)
	return err
}

// ReceiptsOwed are paid orders whose receipt was claimed more than olderThan seconds ago and
// has not gone yet (a mail that failed): reconciliation mails them again.
func (s *Service) ReceiptsOwed(olderThan int64) ([]Order, error) {
	rows, err := s.db.QueryContext(context.Background(), "SELECT "+orderColumns+" FROM store_orders WHERE state='paid' AND receipt_owed IS NOT NULL AND receipt_owed<=? AND receipt_sent IS NULL ORDER BY receipt_owed", s.Now()-olderThan)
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

// mail is the service's way to send a store mail (the receipt): always the configured
// transport -- the "smtp" block, else the host's sendmail -- also in the loopback development
// configuration. The loopback test folder (test_mail_dir) takes only the token mails, in PHP's
// record format ({email, purpose, token}, read by portal-membership's flow test); a receipt is
// not such a record. (Fix round after the first test-mode trial, 8: this comment used to say
// the opposite; the code was right.) A test replaces the transport with Handler.sendMail.
func (h *Handler) mail(config Config) func(to, subject, body string) error {
	if h.sendMail != nil {
		return h.sendMail
	}
	return func(to, subject, body string) error {
		if config.SMTPPresent && config.SMTP == nil {
			return ErrMailUnavailable
		}
		mailer := Mailer{Sender: config.Sender, SMTP: config.SMTP}
		if h.Mailer != nil {
			mailer = h.Mailer(config)
		}
		return mailer.Send(to, subject, body)
	}
}

// ConfigMailer is the transport a command uses for store mails (reconciliation's receipts).
func ConfigMailer(config Config) func(to, subject, body string) error {
	return (&Handler{}).mail(config)
}

// SendReceipt mails the receipt of a paid order (a command after reconciliation).
func (s *Service) SendReceipt(o Order, send func(to, subject, body string) error) error {
	return s.sendReceipt(o, send)
}
