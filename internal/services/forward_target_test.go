package services

import (
	"strings"
	"testing"
)

// Every character that could end or extend the directive a forwarding target
// is written into (Nginx `return CODE TARGET$request_uri;`, Apache
// `RewriteRule ^(.*)$ TARGET$1 [R=CODE,L]`) is refused, wherever it stands in
// the address, or is not in the text that is written (19 December 2026:
// creation is one more way in).
func TestNormalizeForwardTargetRefusesEveryDirectiveBreakingCharacter(t *testing.T) {
	breaking := []string{" ", "\t", "\r", "\n", "\x00", "\x1b", "\x7f", "\u0085", " ", " ",
		";", "{", "}", "\"", "'", "$", "`", "\\"}
	for _, char := range breaking {
		for _, target := range []string{
			"https://target.example/a" + char + "b",
			"https://target.example/?q=" + char,
			"https://target.example" + char + "/",
			char + "https://target.example/",
			"https://target.example/" + char,
		} {
			if normalized, err := NormalizeForwardTarget(target); err == nil {
				t.Fatalf("%q was accepted as %q", target, normalized)
			}
		}
	}
	// A # starts the fragment: one with text is refused, an empty one is not
	// written.
	if _, err := NormalizeForwardTarget("https://target.example/#x"); err == nil {
		t.Fatal("a fragment was accepted")
	}
	if normalized, err := NormalizeForwardTarget("https://target.example/#"); err == nil && strings.Contains(normalized, "#") {
		t.Fatalf("an empty fragment was written: %q", normalized)
	}
	// Characters outside ASCII in the path are written percent-encoded.
	normalized, err := NormalizeForwardTarget("https://target.example/ş")
	if err != nil || normalized != "https://target.example/%C5%9F" {
		t.Fatalf("got %q, %v", normalized, err)
	}
}

// Apache reads % as a back-reference and ? as a new query string in the
// substitution: such a target is refused for an Apache site, and so is one
// whose written form gains a % (percent-encoding).
func TestApacheRefusesAForwardingTargetWithQueryOrPercent(t *testing.T) {
	for _, target := range []string{"https://target.example/?a=1", "https://target.example/%41", "https://target.example/ş"} {
		normalized, err := NormalizeForwardTarget(target)
		if err != nil {
			t.Fatalf("%q: %v", target, err)
		}
		if ApacheRefusal(VhostData{ProjectType: "forwarding", ForwardTo: normalized}) == nil {
			t.Fatalf("Apache accepted %q", normalized)
		}
	}
	if err := ApacheRefusal(VhostData{ProjectType: "forwarding", ForwardTo: "https://target.example/a"}); err != nil {
		t.Fatalf("Apache refused a plain target: %v", err)
	}
}
