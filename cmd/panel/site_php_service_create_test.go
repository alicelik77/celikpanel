package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/services"
)

// R3a part 3: a new PHP site refused at its own PHP service. The answer says
// what happened, who acts and how the work resumes; only an administrator's
// carries the Agent's line (it can name this server's paths).
func TestANewSiteRefusedAtItsOwnPHPServiceSaysWhoActs(t *testing.T) {
	cause := services.NewSitePHPServiceFailedError("php_service_ping_failed: the socket /run/celikphp/9/php.sock does not accept a connection")
	if cause.Reason != "php_service_ping_failed" || !strings.HasPrefix(cause.Detail, "the socket") {
		t.Fatalf("parsed %+v", cause)
	}
	for _, c := range []struct {
		err       error
		role      string
		reason    string
		status    int
		hasDetail bool
	}{
		{errors.Join(cause), roleAdmin, sitePHPServiceFailed, http.StatusBadGateway, true},
		{errors.Join(cause), roleCustomer, sitePHPServiceFailed, http.StatusBadGateway, false},
		{errors.Join(cause, errors.New("rollback site metadata: retained domain 4 and site 9")), roleAdmin, sitePHPServiceUnconfirmed, http.StatusBadGateway, true},
		{errors.Join(services.NewSitePHPServiceFailedError("php_service_program_missing: /usr/sbin/php-fpm8.4 is not on this server")), roleAdmin, sitePHPServiceProgramMissing, http.StatusConflict, true},
		{errors.Join(services.NewSitePHPServiceFailedError("php_service_file_kept: /etc/celikpanel-php/9.conf is not CelikPanel's")), roleCustomer, sitePHPServiceFileKept, http.StatusBadGateway, false},
		// R3a third fix round (MINOR-2): a unit file of the site number already there for another account.
		{errors.Join(services.NewSitePHPServiceFailedError("per_site_php_identity: the unit file /etc/systemd/system/celikphp-9.service runs as other_example_com, not as the site's account shop_example_com")), roleCustomer, sitePHPServiceRefused, http.StatusBadGateway, false},
	} {
		failed, confirmed, ok := sitePHPServiceFailure(c.err)
		if !ok {
			t.Fatalf("not found in %v", c.err)
		}
		recorder := httptest.NewRecorder()
		writeSitePHPServiceFailed(recorder, &Caller{ID: 1, Role: c.role}, "shop.example.com", "8.4", failed, confirmed)
		var body apiErrorBody
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if recorder.Code != c.status || body.Code != errCodeSitePHPServiceFailed || body.Reason != c.reason || body.Vars["domain"] != "shop.example.com" {
			t.Fatalf("%s: %d %+v", c.reason, recorder.Code, body)
		}
		if strings.Contains(body.Error, "{") || !strings.Contains(body.Error, "shop.example.com") || strings.Contains(body.Error, "celikphp") {
			t.Fatalf("%s: words %q", c.reason, body.Error)
		}
		if (len(body.Details) == 1) != c.hasDetail {
			t.Fatalf("%s %s: details %q", c.reason, c.role, body.Details)
		}
		if c.reason == sitePHPServiceProgramMissing && body.Action != "/components" {
			t.Fatalf("no way to the Components page: %+v", body)
		}
	}
	if _, _, ok := sitePHPServiceFailure(errors.New("site creation failed")); ok {
		t.Fatal("another failure was read as the PHP service's")
	}
	// Both creation paths answer it.
	for _, file := range []string{"domain_handlers.go", "import_handlers.go"} {
		if !strings.Contains(readPanelSource(t, file), "sitePHPServiceFailure(err)") {
			t.Fatalf("%s does not answer a refused PHP service", file)
		}
	}
}
