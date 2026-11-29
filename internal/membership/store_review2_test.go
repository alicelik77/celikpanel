package membership

// The second fix round after the independent review of the S2 fix rounds (29 November 2026):
// each test fails without its fix.

import (
	"net/http"
	"strings"
	"testing"
)

// 1. The payments list never says "not paid" about money it cannot know about: the member paid
// on the provider's page, the return page was never loaded and no webhook came. The list does not
// ask the provider, so it says "not confirmed yet" and leads to the order's page, which asks the
// provider and confirms the payment. Before the fix the list said "not paid yet" until a webhook,
// the order page or reconciliation confirmed it.
func TestThePaymentsListNeverSaysNotPaidAboutAPayment(t *testing.T) {
	site := newStoreSite(t, "test", "test")
	session := site.buy()
	order := must(site.s.OrderByProviderRef("stripe", session))
	site.stripe.pay(session) // paid at the provider; no return page, no webhook
	for lang, words := range map[string][2]string{
		"en": {"not confirmed yet", "not paid"},
		"tr": {"henüz onaylanmadı", "ödenmedi"},
	} {
		_, _, home := site.page(http.MethodGet, "lang="+lang, nil)
		link := `<a href="?action=order&amp;id=` + order.ID + `&amp;lang=` + lang + `">` + words[0] + `</a>`
		if !strings.Contains(home, link) || strings.Contains(home, words[1]) {
			t.Fatalf("%s: the payments list of a payment the provider has: %s", lang, home)
		}
	}
	if got := must(site.s.GetOrder(order.ID)); got.State != OrderPending {
		t.Fatalf("the home page changed the order: %s", got.State)
	}
	_, _, page := site.page(http.MethodGet, "action=order&id="+order.ID+"&lang=en", nil)
	if !strings.Contains(page, "Paid.") {
		t.Fatalf("the order's page does not confirm it: %s", page)
	}
}
