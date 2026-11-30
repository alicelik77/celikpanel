package main

import (
	"net/http"
	"testing"
)

// Slice B1, fix round 1 after the first independent review (30 November
// 2026). Test values only: no real cookie, pass or proof appears here.

// Point 5: a tool path is taken only in its clean form - the reviewer's
// shapes reach neither the other tool nor the Agent's PHP check.
func TestDBToolsDoorTakesOnlyCleanPaths(t *testing.T) {
	f := newDoorFixture(t)
	tools := f.open(t, doorAdminID, "phpmyadmin")
	signedIn := []*http.Cookie{panelCookie(f.tokens[doorAdminID]), tools}
	sameOrigin := map[string]string{"Sec-Fetch-Site": "same-origin"}
	for _, shape := range []string{
		"/dbtool/phpmyadmin/../phppgadmin/",
		"/dbtool/phpmyadmin/../phppgadmin/index.php",
		"/dbtool/phpmyadmin/../../__celikpanel_php_check/phpmyadmin",
		"/dbtool/phpmyadmin/%2e%2e/phppgadmin/",
		"/dbtool/phpmyadmin/%2E%2E/%2e%2e/__celikpanel_php_check/phpmyadmin",
		"/dbtool/phpmyadmin/..%2fphppgadmin/",
		"/dbtool/phpmyadmin/..%2F..%2F__celikpanel_php_check%2Fphpmyadmin",
		"/dbtool/phpmyadmin/..%5c..%5c__celikpanel_php_check/phpmyadmin",
		"/dbtool/phpmyadmin/%2e/index.php",
		"/dbtool/phpmyadmin/./index.php",
		"/dbtool/phpmyadmin//index.php",
		"/dbtool/phppgadmin/../phpmyadmin/",
	} {
		recorder := f.send(t, shape, doorRequest{cookies: signedIn, headers: sameOrigin})
		if recorder.Code != http.StatusNotFound || doorReason(recorder) != string(dbToolsReasonNotFound) || f.reached != 0 {
			t.Fatalf("%s: %d %q, tool reached %d", shape, recorder.Code, doorReason(recorder), f.reached)
		}
	}
	// Another host name still gets 421, not the page.
	if recorder := f.send(t, "/dbtool/phpmyadmin/../phppgadmin/", doorRequest{host: "evil.example:1924", cookies: signedIn}); recorder.Code != http.StatusMisdirectedRequest {
		t.Fatalf("an unclean path under another host name: %d", recorder.Code)
	}
	// The clean form reaches the tool.
	if recorder := f.send(t, "/dbtool/phpmyadmin/index.php", doorRequest{cookies: signedIn, headers: sameOrigin}); recorder.Code != http.StatusOK || f.reached != 1 {
		t.Fatalf("the clean path: %d, reached %d", recorder.Code, f.reached)
	}
}
