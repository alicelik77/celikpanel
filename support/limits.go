package support

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// clientKey is the visitor's address as the domain's web server saw it. The web server adds it at the
// right end of X-Forwarded-For; whatever stands to the left came from the visitor and is not read. The
// header is believed only on the Unix socket and from a connection on this machine. IPv6 counts per /64.
// The address is used for the limits only and stays in memory: no record and no log line holds it.
func clientKey(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(host)
	local, _ := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if local != nil && local.Network() == "unix" || ip != nil && ip.IsLoopback() {
		ip = nil
		if lines := r.Header.Values("X-Forwarded-For"); len(lines) > 0 {
			last := lines[len(lines)-1]
			last = last[strings.LastIndexByte(last, ',')+1:]
			ip = net.ParseIP(strings.TrimSpace(last)) // unreadable: "unknown", never the visitor's choice
		}
	}
	if ip == nil {
		return "unknown"
	}
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	return ip.Mask(net.CIDRMask(64, 128)).String() + "/64"
}

// window counts events of one kind over a sliding time.
type window struct {
	max  int
	span time.Duration
	at   []time.Time
}

func (w *window) trim(now time.Time) {
	since := now.Add(-w.span)
	i := 0
	for i < len(w.at) && !w.at[i].After(since) {
		i++
	}
	w.at = w.at[i:]
}

// wait is how long until one more fits; 0 means now.
func (w *window) wait(now time.Time) time.Duration {
	w.trim(now)
	if len(w.at) < w.max {
		return 0
	}
	return w.at[len(w.at)-w.max].Add(w.span).Sub(now)
}

func (w *window) drop(t time.Time) {
	for i := len(w.at) - 1; i >= 0; i-- {
		if w.at[i].Equal(t) {
			w.at = append(w.at[:i:i], w.at[i+1:]...)
			return
		}
	}
}

// limiter counts per address and in all. Memory only.
type limiter struct {
	mu      sync.Mutex
	perKey  map[string]*window
	keyMax  int
	keySpan time.Duration
	keysMax int
	all     []*window
}

func newLimiter(keyMax int, keySpan time.Duration, all ...*window) *limiter {
	return &limiter{perKey: map[string]*window{}, keyMax: keyMax, keySpan: keySpan, keysMax: 20000, all: all}
}

// take counts one event for key. Where a limit is reached it counts nothing and says how long to wait
// and whether the limit is this address's own.
func (l *limiter) take(key string, now time.Time) (wait time.Duration, own, ok bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	mine := l.perKey[key]
	if mine != nil {
		if d := mine.wait(now); d > 0 {
			return d, true, false
		}
	}
	for _, w := range l.all {
		if d := w.wait(now); d > 0 {
			return d, false, false
		}
	}
	if mine == nil {
		if len(l.perKey) >= l.keysMax {
			for k, w := range l.perKey {
				if w.trim(now); len(w.at) == 0 {
					delete(l.perKey, k)
				}
			}
			if len(l.perKey) >= l.keysMax {
				return 10 * time.Minute, false, false
			}
		}
		mine = &window{max: l.keyMax, span: l.keySpan}
		l.perKey[key] = mine
	}
	mine.at = append(mine.at, now)
	for _, w := range l.all {
		w.at = append(w.at, now)
	}
	return 0, false, true
}

// give takes back an event counted at that time.
func (l *limiter) give(key string, at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if w := l.perKey[key]; w != nil {
		if w.drop(at); len(w.at) == 0 {
			delete(l.perKey, key)
		}
	}
	for _, w := range l.all {
		w.drop(at)
	}
}

// seed counts an earlier event in the totals (after a restart, from the stored reports). Oldest first.
func (l *limiter) seed(at time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, w := range l.all {
		w.at = append(w.at, at)
	}
}

// eventLog writes one line per event: the time, the outcome and how often it has occurred since the
// start. The outcomes are fixed words; no line ever holds a text, a name or an address of a visitor.
type eventLog struct {
	mu     sync.Mutex
	w      io.Writer
	counts map[string]int
	now    func() time.Time
}

func newEventLog(w io.Writer) *eventLog {
	return &eventLog{w: w, counts: map[string]int{}, now: time.Now}
}

func (l *eventLog) count(outcome string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.counts[outcome]++
	fmt.Fprintf(l.w, "%s outcome=%s count=%d\n", l.now().UTC().Format(time.RFC3339), outcome, l.counts[outcome])
}

func (l *eventLog) line(text string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Fprintf(l.w, "%s %s\n", l.now().UTC().Format(time.RFC3339), text)
}
