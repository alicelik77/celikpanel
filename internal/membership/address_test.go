package membership

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestForwardedAddress(t *testing.T) {
	for name, c := range map[string]struct {
		peer   string
		header []string
		want   string
	}{
		"the web server's own value":               {"127.0.0.1:5000", []string{"8.8.8.8"}, "8.8.8.8"},
		"over IPv6 loopback":                       {"[::1]:5000", []string{"2a00:1450::1"}, "2a00:1450::1"},
		"an IPv4 address written as IPv6":          {"127.0.0.1:5000", []string{"::ffff:8.8.8.8"}, "8.8.8.8"},
		"a visitor who sent a value first":         {"127.0.0.1:5000", []string{"1.1.1.1, 8.8.8.8"}, "8.8.8.8"},
		"a visitor who sent many":                  {"127.0.0.1:5000", []string{"1.1.1.1,9.9.9.9 ,127.0.0.1,\t8.8.8.8 "}, "8.8.8.8"},
		"a visitor's line before the web server's": {"127.0.0.1:5000", []string{"1.1.1.1", "8.8.8.8"}, "8.8.8.8"},
		"nonsense before the web server's value":   {"127.0.0.1:5000", []string{"\"><script>, ,,unknown, 8.8.8.8"}, "8.8.8.8"},
		"a visitor on this machine":                {"127.0.0.1:5000", []string{"127.0.0.1"}, "127.0.0.1"},
		"no header: a check made on this machine":  {"127.0.0.1:5000", nil, "127.0.0.1"},
		"an empty header":                          {"127.0.0.1:5000", []string{""}, ""},
		"a list that ends empty":                   {"127.0.0.1:5000", []string{"8.8.8.8,"}, ""},
		"no address at the end":                    {"127.0.0.1:5000", []string{"8.8.8.8, unknown"}, ""},
		"a port at the end":                        {"127.0.0.1:5000", []string{"8.8.8.8:443"}, ""},
		"an IPv6 zone":                             {"127.0.0.1:5000", []string{"fe80::1%eth0"}, ""},
		"an address in another notation":           {"127.0.0.1:5000", []string{"0x08080808"}, ""},
		"leading zeros":                            {"127.0.0.1:5000", []string{"010.8.8.8"}, ""},
		"a peer that is not this machine":          {"192.0.2.7:5000", []string{"8.8.8.8"}, ""},
		"another machine without the header":       {"192.0.2.7:5000", nil, ""},
		"a peer without a port":                    {"unix", []string{"8.8.8.8"}, ""},
	} {
		r := httptest.NewRequest(http.MethodGet, "/account/", nil)
		r.RemoteAddr = c.peer
		if c.header != nil {
			r.Header["X-Forwarded-For"] = c.header
		}
		// Other names visitors use for the same lie are never read.
		for _, other := range []string{"X-Real-Ip", "Forwarded", "Client-Ip", "True-Client-Ip", "X-Client-Ip"} {
			r.Header.Set(other, "9.9.9.9")
		}
		if got := ForwardedAddress(r); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

// End to end: the bound address is the web server's, a lie changes nothing, and a web server
// that says nothing useful is answered 503, never a refusal.
func TestAVisitorCannotChooseTheBoundAddress(t *testing.T) {
	a := newAPIServer(t)
	a.handler.RemoteAddr = ForwardedAddress
	issued, s := a.issueKey()
	body, _ := json.Marshal(map[string]string{"key": issued.Key, "server_id": strings.Repeat("a", 64), "hostname": "h.example.com"})
	ask := func(forwarded ...string) (int, string) {
		request, _ := http.NewRequest(http.MethodPost, a.url+"?action=activate", strings.NewReader(string(body)))
		request.Header.Set("Content-Type", "application/json")
		if forwarded != nil {
			request.Header["X-Forwarded-For"] = forwarded
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		var out struct{ Error string }
		_ = json.NewDecoder(response.Body).Decode(&out)
		return response.StatusCode, out.Error
	}
	if status, code := ask("9.9.9.9, unknown"); status != 503 || code != "service_unavailable" {
		t.Fatalf("no readable address: %d %s", status, code)
	}
	if status, code := ask(); status != 400 || code != "invalid_server_ip" {
		t.Fatalf("a request from this machine itself: %d %s", status, code)
	}
	if status, code := ask("9.9.9.9, 8.8.8.8"); status != 200 {
		t.Fatalf("activation: %d %s", status, code)
	}
	var bound string
	if err := s.DB().QueryRow("SELECT server_ip FROM licenses WHERE id=$1", issued.ID).Scan(&bound); err != nil || bound != "8.8.8.8" {
		t.Fatalf("bound to %q %v", bound, err)
	}
	if status, code := ask("8.8.8.8, 9.9.9.9"); status != 400 || code != "license_in_use" {
		t.Fatalf("another server that claims the bound address: %d %s", status, code)
	}
}

// Nothing here sells: the addresses the shop of a later release will use are the ordinary
// sign-in page, and a form posted to them changes nothing.
func TestThereIsNoShop(t *testing.T) {
	a := newAPIServer(t)
	for _, action := range []string{"buy", "order", "receipt", "webhook"} {
		status, _, body := a.call(http.MethodGet, action, "", nil)
		if status != 200 || strings.Contains(strings.ToLower(body), "stripe") {
			t.Errorf("%s: %d", action, status)
		}
		if status, header, body := a.call(http.MethodPost, action, "application/json", []byte(`{"id":"evt_1","type":"x"}`)); status != 200 ||
			!strings.Contains(body, "Oturumunuz yenilendi") || header.Get("Location") != "" {
			t.Errorf("a post to %s: %d %q", action, status, header.Get("Location"))
		}
	}
}

func TestSocketAndLimitAddress(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/account/", nil)
	r.RemoteAddr = "@"
	if got := SocketAddress(r); got != "127.0.0.1" {
		t.Errorf("a check made on this machine: %q", got)
	}
	r.Header.Set("X-Forwarded-For", "1.1.1.1, 8.8.8.8")
	if got := SocketAddress(r); got != "8.8.8.8" {
		t.Errorf("a visitor: %q", got)
	}
	r.Header.Set("X-Forwarded-For", "unknown")
	if got := SocketAddress(r); got != "" {
		t.Errorf("no address: %q", got)
	}
	for address, want := range map[string]string{"8.8.8.8": "8.8.8.8", "2001:db8:1:2:3:4:5:6": "2001:db8:1:2::/64", "2001:db8:1:2::9": "2001:db8:1:2::/64", "2001:db8:1:3::9": "2001:db8:1:3::/64"} {
		if got := limitAddress(address); got != want {
			t.Errorf("%s: %s, want %s", address, got, want)
		}
	}
}
