package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The pdnsutil 5.0.2 outputs below were captured on Ubuntu 26.04
// (pdns-server 5.0.2-1build1) on 17 December 2026, with the zone made and
// signed through the panel. Only the DNSKEY public key text is replaced. The
// old spelling (show-zone) printed the same bytes as zone show. The Agent must
// read them exactly as it reads the 4.x outputs.
// Ciktilar Ubuntu 26.04'te pdns 5.0.2 ile alindi; Agent onlari 4.x
// ciktilari gibi okumalidir.
func readPDNS502Fixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "pdnsutil-5.0.2", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// stubPDNSUtilAnswers makes pdnsutil answer each argument line from the map;
// any other call fails with 5.0.2's own unknown-command words and exit 1.
func stubPDNSUtilAnswers(t *testing.T, answers map[string]string) *[]string {
	t.Helper()
	oldCommand := dnssecCommand
	calls := []string{}
	dnssecCommand = func(name string, args ...string) ([]byte, error) {
		call := strings.Join(args, " ")
		calls = append(calls, call)
		if out, ok := answers[call]; ok && name == "pdnsutil" {
			return []byte(out), nil
		}
		return []byte(readPDNS502Fixture(t, "unknown-command.txt")), errors.New("exit status 1")
	}
	t.Cleanup(func() { dnssecCommand = oldCommand })
	return &calls
}

func TestPDNSUtil502ZoneShowReadsLikeFourX(t *testing.T) {
	const zone = "pd26walk.test"
	for _, tc := range []struct {
		name    string
		answers map[string]string
		secured bool
		ds      []string
		calls   []string
	}{
		{
			name:    "5.0.2 signed",
			answers: map[string]string{"zone show " + zone: readPDNS502Fixture(t, "zone-show-signed.txt")},
			secured: true,
			// The digest comment stays part of the rdata, exactly as
			// Debian 13's 4.9.20 printed it in the same lab run.
			ds: []string{
				"51879 13 2 2aa7249481fa555d1639ddd13b38a605f73555a2e08453553c3b348afec29afe ; ( SHA256 digest )",
				"51879 13 4 5b41ebbc24ce15285cf196f4479e308f33d62dbbdf91896c71a67a9701481c78cf9cded8aa0674594f47cdb47597d2b3 ; ( SHA-384 digest )",
			},
			calls: []string{"zone show " + zone},
		},
		{
			name:    "5.0.2 unsigned",
			answers: map[string]string{"zone show " + zone: readPDNS502Fixture(t, "zone-show-unsigned.txt")},
			calls:   []string{"zone show " + zone},
		},
		{
			name:    "4.x signed (current syntax)",
			answers: map[string]string{"zone show " + zone: "ID = 1 (CSK), tag = 12345\nDS = example.test. IN DS 12345 13 2 AABBCC\n"},
			secured: true,
			ds:      []string{"12345 13 2 AABBCC"},
			calls:   []string{"zone show " + zone},
		},
		{
			name:    "4.x signed (old syntax only)",
			answers: map[string]string{"show-zone " + zone: "ID = 1, tag = 23456\nDS = example.test. IN DS 23456 13 2 DDEEFF\n"},
			secured: true,
			ds:      []string{"23456 13 2 DDEEFF"},
			calls:   []string{"zone show " + zone, "show-zone " + zone},
		},
		{
			name:    "4.x unsigned",
			answers: map[string]string{"zone show " + zone: "Zone is not secured\n"},
			calls:   []string{"zone show " + zone},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := stubPDNSUtilAnswers(t, tc.answers)
			secured, ds, _, err := zoneDNSSECState(zone)
			if err != nil {
				t.Fatal(err)
			}
			if secured != tc.secured || !reflect.DeepEqual(ds, tc.ds) {
				t.Fatalf("secured=%v DS=%q, want %v %q", secured, ds, tc.secured, tc.ds)
			}
			if !reflect.DeepEqual(*calls, tc.calls) {
				t.Fatalf("pdnsutil calls=%q, want %q", *calls, tc.calls)
			}
		})
	}
}

func TestPDNSUtil502MissingZoneIsAnAnswerNotASyntaxMismatch(t *testing.T) {
	// 5.0.2 exits 1 for a zone it does not have; that is not a reason to
	// try the old spelling, and it gives no DS.
	const zone = "nosuch.pd26.test"
	oldCommand := dnssecCommand
	calls := 0
	dnssecCommand = func(string, ...string) ([]byte, error) {
		calls++
		return []byte(readPDNS502Fixture(t, "no-such-zone.txt")), errors.New("exit status 1")
	}
	t.Cleanup(func() { dnssecCommand = oldCommand })
	secured, ds, _, err := zoneDNSSECState(zone)
	if err == nil || secured || ds != nil || calls != 1 {
		t.Fatalf("secured=%v DS=%q err=%v calls=%d", secured, ds, err, calls)
	}
	if !pdnsutilSyntaxMismatch([]byte(readPDNS502Fixture(t, "unknown-command.txt"))) {
		t.Fatal("5.0.2's unknown-command words are not read as a syntax mismatch")
	}
}
