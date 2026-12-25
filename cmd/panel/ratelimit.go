package main

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// rateLimiter is a simple in-memory, per-key sliding-window limiter. It
// fits the single-binary model: no external store, no dependency. It is
// used to slow down credential guessing on the login endpoint.
//
// rateLimiter, basit bir bellek-içi, anahtar-başına kayan-pencere
// sınırlayıcıdır. Tek-binary modeline uyar: harici depo yok, bağımlılık
// yok. Giriş uç noktasında kimlik bilgisi tahminini yavaşlatmak için
// kullanılır.
type rateLimiter struct {
	mu        sync.Mutex
	hits      map[string][]time.Time
	limit     int
	window    time.Duration
	lastSweep time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		hits:   make(map[string][]time.Time),
		limit:  limit,
		window: window,
	}
}

// reset forgets every recorded attempt, under the limiter's own lock, so a
// limiter shared with running goroutines is never replaced underneath them.
func (l *rateLimiter) reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.hits = make(map[string][]time.Time)
	l.lastSweep = time.Time{}
}

// allow records an attempt for key and reports whether it is within the
// limit. Timestamps older than the window are pruned on each call.
// allow, key için bir deneme kaydeder ve limitin içinde olup olmadığını
// bildirir. Pencereden eski zaman damgaları her çağrıda budanır.
func (l *rateLimiter) allow(key string) bool { return l.allowUpTo(0, key) }

// allowUpTo is allow with a ceiling on the keys kept at once (0: none). While
// that many keys are kept, a key that is not one of them passes uncounted; the
// ones already counted stay counted.
// allowUpTo, aynı anda tutulan anahtar sayısına tavan koyan allow'dur.
func (l *rateLimiter) allowUpTo(keys int, key string) bool {
	now := time.Now()
	cutoff := now.Add(-l.window)

	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweepLocked(now, cutoff)

	recent := l.recentLocked(key, cutoff)
	if len(recent) >= l.limit {
		return false
	}
	if keys > 0 && len(recent) == 0 && len(l.hits) >= keys {
		return true
	}

	l.hits[key] = append(recent, now)
	return true
}

// sweepLocked: traffic from one-off keys (for example, scanned source
// addresses) must not make the map grow forever. It sweeps the complete map at
// most once per window; the hot path still only prunes the current key.
func (l *rateLimiter) sweepLocked(now, cutoff time.Time) {
	if !l.lastSweep.IsZero() && now.Sub(l.lastSweep) < l.window {
		return
	}
	for candidate, timestamps := range l.hits {
		kept := timestamps[:0]
		for _, timestamp := range timestamps {
			if timestamp.After(cutoff) {
				kept = append(kept, timestamp)
			}
		}
		if len(kept) == 0 {
			delete(l.hits, candidate)
			continue
		}
		l.hits[candidate] = kept
	}
	l.lastSweep = now
}

// recentLocked prunes key to the attempts inside the window and returns them.
func (l *rateLimiter) recentLocked(key string, cutoff time.Time) []time.Time {
	recent := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	if len(recent) == 0 {
		delete(l.hits, key)
		return nil
	}
	l.hits[key] = recent
	return recent
}

// reserve records one attempt for every key at once, and only when every key
// is below its limit. An attempt is taken before it is made, so attempts sent
// together cannot all pass while the count is still low. It returns the time
// to hand to giveBack when the attempt turns out not to count.
// reserve, her anahtar için aynı anda bir deneme kaydeder; yalnız hepsi
// sınırın altındaysa. Deneme yapılmadan önce alınır.
func (l *rateLimiter) reserve(keys ...string) (time.Time, bool) {
	now := time.Now()
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweepLocked(now, cutoff)
	for _, key := range keys {
		if len(l.recentLocked(key, cutoff)) >= l.limit {
			return time.Time{}, false
		}
	}
	for _, key := range keys {
		l.hits[key] = append(l.hits[key], now)
	}
	return now, true
}

// giveBack removes the attempt reserve recorded at the time at, for every key.
// giveBack, reserve'in kaydettiği denemeyi geri verir.
func (l *rateLimiter) giveBack(at time.Time, keys ...string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, key := range keys {
		hits := l.hits[key]
		for i := len(hits) - 1; i >= 0; i-- {
			if hits[i].Equal(at) {
				l.hits[key] = append(hits[:i], hits[i+1:]...)
				break
			}
		}
		if len(l.hits[key]) == 0 {
			delete(l.hits, key)
		}
	}
}

// clientIP extracts the remote IP without the port. Behind a trusted
// reverse proxy this would consult X-Forwarded-For; direct exposure uses
// RemoteAddr as the source of truth.
// clientIP, uzak IP'yi port olmadan çıkarır. Güvenilir bir ters vekil
// arkasında X-Forwarded-For'a bakılırdı; doğrudan erişimde RemoteAddr
// doğruluğun kaynağıdır.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// blocked reports whether key has reached its limit in the current window,
// without recording an attempt. The API token layer counts only failed
// sign-ins (allow on a failure) and asks blocked before every attempt.
// blocked, bir deneme kaydetmeden anahtarın sınıra ulaşıp ulaşmadığını söyler.
func (l *rateLimiter) blocked(key string) bool {
	cutoff := time.Now().Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	recent := 0
	for _, t := range l.hits[key] {
		if t.After(cutoff) {
			recent++
		}
	}
	return recent >= l.limit
}

// retryAfter reports how long until key falls below its limit again (zero
// when it is not at its limit), without recording an attempt.
// retryAfter, anahtarın yeniden sınırın altına düşmesine kalan süreyi söyler.
func (l *rateLimiter) retryAfter(key string) time.Duration {
	now := time.Now()
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	var recent []time.Time
	for _, t := range l.hits[key] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	if len(recent) < l.limit {
		return 0
	}
	// The window frees a place when the oldest attempt still counted leaves it.
	oldest := recent[len(recent)-l.limit]
	if wait := oldest.Add(l.window).Sub(now); wait > 0 {
		return wait
	}
	return 0
}
