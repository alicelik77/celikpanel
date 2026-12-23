package main

import (
	"reflect"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

func nightCopies(kinds ...string) []mailNightCopy {
	var out []mailNightCopy
	for i, kind := range kinds {
		at := time.Date(2026, 12, 1+i, 2, 30, 0, 0, time.UTC)
		one, ok := parseMailNightCopy(mailNightName(i+1, at, kind))
		if !ok {
			panic("name")
		}
		out = append(out, one)
	}
	return out
}

func numbers(copies []mailNightCopy) []int {
	out := []int{}
	for _, one := range copies {
		out = append(out, one.sequence)
	}
	return out
}

func TestMailNightNamesAreExact(t *testing.T) {
	for _, bad := range []string{"", ".work-000001-20261223T023000Z-night", "000001-20261223T023000Z", "1-20261223T023000Z-night",
		"000000-20261223T023000Z-night", "000001-20261323T023000Z-night", "000001-20261223T023000Z-night/x", "000001-20261223T023000Z-night\n"} {
		if _, ok := parseMailNightCopy(bad); ok {
			t.Fatalf("%q was taken for a whole copy", bad)
		}
	}
	at := time.Date(2026, 12, 23, 2, 30, 0, 0, time.UTC)
	one, ok := parseMailNightCopy(mailNightName(1234567, at, "now"))
	if !ok || one.sequence != 1234567 || !one.at.Equal(at) || one.kind != "now" {
		t.Fatalf("one = %+v %v", one, ok)
	}
}

func TestMailNightKeepingCountsNightsAndNeverTheClock(t *testing.T) {
	n, w := transport.MailNightKindNight, transport.MailNightKindPressed
	if got := numbers(mailNightsToPrune(nightCopies(n, n, n, n, n), 3)); !reflect.DeepEqual(got, []int{1, 2}) {
		t.Fatalf("nights: %v", got)
	}
	// Five presses push out no night.
	if got := numbers(mailNightsToPrune(nightCopies(n, n, n, w, w, w, w, w), 3)); !reflect.DeepEqual(got, []int{4, 5}) {
		t.Fatalf("presses: %v", got)
	}
	// A pressed copy older than the oldest kept night goes, once all nights
	// are there; not before.
	if got := numbers(mailNightsToPrune(nightCopies(w, n, n, n), 3)); !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("old press: %v", got)
	}
	if got := numbers(mailNightsToPrune(nightCopies(w, n, n), 3)); len(got) != 0 {
		t.Fatalf("old press while nights are missing: %v", got)
	}
	// The clock was set back a month: the newest by number stays.
	copies := nightCopies(n, n, n)
	back, _ := parseMailNightCopy(mailNightName(4, time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), n))
	copies = append(copies, back)
	sortMailNightCopies(copies)
	if got := numbers(mailNightsToPrune(copies, 3)); !reflect.DeepEqual(got, []int{1}) {
		t.Fatalf("clock set back: %v", got)
	}
	if held := mailNightHeldOf(copies, 5); held.Copies != 4 || held.NewestAt != "2026-11-01T00:00:00Z" {
		t.Fatalf("held = %+v", held)
	}
}

func TestMailNightDiskFloorLeavesTheNewestThree(t *testing.T) {
	n, w := transport.MailNightKindNight, transport.MailNightKindPressed
	for _, c := range []struct {
		kinds []string
		gone  []int
	}{
		{[]string{n, n, n}, []int{}},
		{[]string{n, n, n, n, n}, []int{1, 2}},
		{[]string{n, n, n, w, w}, []int{4, 5}},
		{[]string{n, w, w, w, w}, []int{2, 3}},
		{[]string{w}, []int{}},
	} {
		if got := numbers(mailNightEvictable(nightCopies(c.kinds...))); !reflect.DeepEqual(got, c.gone) {
			t.Fatalf("%v: %v, want %v", c.kinds, got, c.gone)
		}
	}
}
