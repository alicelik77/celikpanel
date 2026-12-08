package main

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// alpha.157 eleventh fix round (the lab's third run, 4 Dec 2026): the
// security emergency's unlock with sites whose PHP runs in a service of their
// own. Seams only: nothing starts, enables or loads a real unit.

// wantsHost is the emergency's fake systemd (emergencyHost) with the one
// dependency the lab found: a site's own PHP service is WantedBy= the
// version's shared service (its [Install] section), so a start of the shared
// service starts every site's own service that is enabled at that moment,
// whether it ran before or not. failOnce fails one systemctl call once (an
// Agent cut short at that step).
type wantsHost struct {
	*emergencyHost
	shared   string
	failOnce string
}

func (h *wantsHost) systemctl(args ...string) ([]byte, error) {
	call := strings.Join(args, " ")
	if h.failOnce != "" && call == h.failOnce {
		h.failOnce = ""
		return []byte("the Agent stopped here"), errors.New("exit status 1")
	}
	out, err := h.emergencyHost.systemctl(args...)
	if err == nil && call == "start "+h.shared+".service" {
		for name, u := range h.units {
			if strings.HasPrefix(name, "celikphp-") && u.enabled && !u.masked {
				u.active = true
			}
		}
	}
	return out, err
}

// wantsEmergencyHost is PHP 8.4 with its shared service `shared` and three
// sites' own services: two that run, and one the administrator stopped by
// hand before the lock and left enabled (the lab's celikphp-82; one that had
// failed reads the same).
func wantsEmergencyHost(t *testing.T, shared string) *wantsHost {
	t.Helper()
	h := &wantsHost{emergencyHost: &emergencyHost{units: map[string]*emergencyHostUnit{
		shared:        {active: true, enabled: true},
		"celikphp-12": {active: true, enabled: true},
		"celikphp-13": {active: true, enabled: true},
		"celikphp-14": {active: false, enabled: true},
	}}, shared: shared}
	oldSystemctl, oldCandidates := emergencySystemctl, emergencyUnitCandidates
	t.Cleanup(func() { emergencySystemctl, emergencyUnitCandidates = oldSystemctl, oldCandidates })
	emergencySystemctl = h.systemctl
	emergencyUnitCandidates = func(string, string) ([]string, error) {
		return []string{shared, "celikphp-12", "celikphp-13", "celikphp-14"}, nil
	}
	return h
}

// The unlock issues the shared service's steps (unmask, start) first and the
// sites' own services' steps after (enable; start only where it ran before
// the lock), whatever the units' names. So when the shared service starts no
// site's service is enabled yet: the one stopped by hand before the lock is
// enabled again and left stopped, every unit reads as its before-image, and
// the unlock is applied. Without the change the steps went in the units'
// read order (celikphp-* before php8.4-fpm): the shared service's start
// pulled in celikphp-14, which the sites' enables had just made wanted, and
// the answer was "celikphp-14 does not read as wanted after the change
// (running true, masked false)".
func TestTheEmergencyUnlockStartsTheSharedServiceBeforeTheSitesOwnServices(t *testing.T) {
	for _, shared := range []string{"php8.4-fpm", "a-php8.4-fpm"} {
		t.Run(shared, func(t *testing.T) {
			h := wantsEmergencyHost(t, shared)
			before := h.inspect(t)
			if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" {
				t.Fatalf("lock %+v (calls %q)", resp, h.calls)
			}
			h.calls = nil
			resp := emergencyLockPHP84(t, false, before)
			want := []string{
				"unmask " + shared + ".service", "start " + shared + ".service",
				"enable celikphp-12.service", "start celikphp-12.service",
				"enable celikphp-13.service", "start celikphp-13.service",
				"enable celikphp-14.service",
			}
			if !resp.Applied || resp.Error != "" || resp.Conflict {
				t.Fatalf("unlock %+v (steps %q)", resp, h.calls)
			}
			if after := h.inspect(t); !reflect.DeepEqual(after, before) {
				t.Fatalf("after the unlock %+v, before the lock %+v", after, before)
			}
			if u := h.units["celikphp-14"]; u.active || !u.enabled {
				t.Fatalf("the service stopped by hand before the lock: %+v, want enabled and not running", *u)
			}
			if !reflect.DeepEqual(h.calls, want) {
				t.Fatalf("unlock steps as issued %q, want %q", h.calls, want)
			}
		})
	}
}

// An unlock cut short (the Agent stopped at one step) leaves every unit
// either as before the lock or as the lock left it, and the next press of
// the re-enable finishes it: right after the shared service's start (no
// site's service enabled yet), between two sites' services, and between a
// site's enable and its start (it then reads as an earlier release's lock:
// stopped, enabled). The finished units are not touched again; the service
// stopped by hand before the lock is never started. Without the change the
// sites' steps came first, the shared service's start came last, pulled in
// celikphp-14 and the second press ended in "does not read as wanted".
func TestAnEmergencyUnlockCutShortIsFinishedByTheNextPress(t *testing.T) {
	for _, c := range []struct {
		cut    string
		second []string // the second press's steps: what was left, nothing more
	}{
		// Right after the shared service's start.
		{"enable celikphp-12.service", []string{"enable celikphp-12.service", "start celikphp-12.service", "enable celikphp-13.service", "start celikphp-13.service", "enable celikphp-14.service"}},
		// Between two sites' own services.
		{"enable celikphp-13.service", []string{"enable celikphp-13.service", "start celikphp-13.service", "enable celikphp-14.service"}},
		// Between a site's enable and its start.
		{"start celikphp-13.service", []string{"start celikphp-13.service", "enable celikphp-14.service"}},
	} {
		cut := c.cut
		t.Run(cut, func(t *testing.T) {
			h := wantsEmergencyHost(t, "php8.4-fpm")
			before := h.inspect(t)
			if resp := emergencyLockPHP84(t, true, nil); !resp.Applied || resp.Error != "" {
				t.Fatalf("lock %+v (calls %q)", resp, h.calls)
			}
			h.failOnce = cut
			first := emergencyLockPHP84(t, false, before)
			if first.Applied || !strings.Contains(first.Error, "systemctl "+cut+" failed") {
				t.Fatalf("the unlock cut short at %q: %+v", cut, first)
			}
			if !h.units["php8.4-fpm"].active || h.units["celikphp-14"].active {
				t.Fatalf("cut short at %q: shared %+v, celikphp-14 %+v", cut, *h.units["php8.4-fpm"], *h.units["celikphp-14"])
			}
			h.calls = nil
			second := emergencyLockPHP84(t, false, before)
			if !second.Applied || second.Error != "" || second.Conflict {
				t.Fatalf("the second press after %q: %+v (calls %q)", cut, second, h.calls)
			}
			if after := h.inspect(t); !reflect.DeepEqual(after, before) {
				t.Fatalf("after the second press %+v, before the lock %+v", after, before)
			}
			if !reflect.DeepEqual(h.calls, c.second) {
				t.Fatalf("the second press's steps %q, want only what was left %q", h.calls, c.second)
			}
		})
	}
}
