package main

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"
)

// The zone on the main DNS server goes through the same decision: one record
// changes, or nothing does.
func TestMailTXTWriteInAZoneOnTheMainDNSServer(t *testing.T) {
	txt := func(name, content string, disabled bool) DNSRecord {
		return DNSRecord{Name: name, Type: "TXT", Content: content, TTL: 300, Disabled: disabled}
	}
	const at, dkim = "customer.test", "celik._domainkey.customer.test"
	records := []DNSRecord{
		{Name: at, Type: "A", Content: "192.0.2.9", TTL: 300},
		txt(at, `"site-verification=1"`, false),
		txt(at, `"v=spf1 include:old.example -all"`, true),
		txt(at, `"V=spf1 ip4:198.51.100.7" " -all"`, false),
		txt(dkim, `"v=DKIM1; p=THEIRS"`, false),
	}
	before, _ := json.Marshal(records)
	write := func(w mailTXTWrite) ([]DNSRecord, error) {
		return w.inRecords(append([]DNSRecord{}, records...))
	}

	spf := mailTXTWrite{Name: at, Family: mailTXTSPF, Old: "V=spf1 ip4:198.51.100.7 -all", Value: "V=spf1 ip4:198.51.100.7 ip4:192.0.2.15 -all"}
	got, err := write(spf)
	if err != nil {
		t.Fatal(err)
	}
	want := append([]DNSRecord{}, records...)
	want[3].Content = `"` + spf.Value + `"`
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("records = %+v", got)
	}
	// The policy it was made from is not there any more.
	for _, old := range []string{"", "v=spf1 -all"} {
		stale := spf
		stale.Old = old
		if _, err := write(stale); !errors.Is(err, errMailTXTChanged) {
			t.Fatalf("made from %q = %v", old, err)
		}
	}
	if _, err := write(mailTXTWrite{Name: dkim, Family: mailTXTDKIM, Value: "v=DKIM1; k=rsa; p=OURS"}); !errors.Is(err, errMailTXTOwners) {
		t.Fatalf("the owner's DKIM record = %v", err)
	}
	got, err = write(mailTXTWrite{Name: "_dmarc." + at, Family: mailTXTDMARC, Value: "v=DMARC1; p=none"})
	if err != nil || len(got) != len(records)+1 || !reflect.DeepEqual(got[:len(records)], records) {
		t.Fatalf("added = %+v %v", got, err)
	}
	if after, _ := json.Marshal(records); string(after) != string(before) {
		t.Fatal("the read records changed")
	}
}

func TestStoredTXTIsReadInEveryForm(t *testing.T) {
	for content, want := range map[string]string{
		`v=spf1 -all`:                "v=spf1 -all",
		`"v=spf1" " -all"`:           "v=spf1 -all",
		`"v=DMARC1\; p=none"`:        "v=DMARC1; p=none",
		`"a\"b\\c\032d"`:             `a"b\c d`,
		`"v=spf1 mx -all`:            "",
		`"v=spf1 mx" -all`:           "",
		`"v=spf1 mx -all" "trailing`: "",
	} {
		if got, ok := storedTXT(content); got != want || ok != (want != "") {
			t.Errorf("%s = %q %v, want %q", content, got, ok, want)
		}
	}
	for value, want := range map[string]string{
		"V=SPF1": mailTXTSPF, "v=spf1 -all": mailTXTSPF, "v=spf10 -all": "", "x v=spf1 -all": "",
		"v = DMARC1 ; p=none": mailTXTDMARC, "v=DMARC10; p=none": "", "v=dkim1;p=A": mailTXTDKIM, "k=rsa; p=A": "", "token": "",
	} {
		if got := mailTXTFamily(value); got != want {
			t.Errorf("%q is %q, want %q", value, got, want)
		}
	}
}

// One wrong resolver answer or none is never a reason to call a record wrong.
func TestSPFThatCannotBeReadOutsideIsNotCalledWrong(t *testing.T) {
	down := func(context.Context, string, uint16) ([]string, error) { return nil, errors.New("timeout") }
	got := judgeSPF(context.Background(), []string{"v=spf1 include:_spf.provider.example -all"}, "customer.test", healthMailHost,
		[]spfSender{{IP: healthMailIPv4, HostHasIt: true}}, []setupProviderRecordLookup{down})
	if !got.Right || got.New != "" {
		t.Fatalf("%+v", got)
	}
}
