package main

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// How the places, the memory and the number of comparisons are shared out
// (23 Dec 2026): by customer (whose domain it is, additional users included),
// by person (who looks) and by domain, so that one of them cannot take from
// the others what they need, and nobody's open list goes for somebody else's.
//
// Yerler, bellek ve bakış sayısı; müşteri, kişi ve alan adı başına bölüşülür.

// mailBackTurns gives a number of places, in order, one at a time to each
// customer.
type mailBackTurns struct {
	places int

	mu      sync.Mutex
	running map[int]bool
	waiting []*mailBackTurn
}

type mailBackTurn struct {
	customer int
	given    chan struct{}
}

// take waits for a place and answers how it is given back; nil when the
// waiting ended first.
func (t *mailBackTurns) take(ctx context.Context, customer int) (give func()) {
	turn := &mailBackTurn{customer: customer, given: make(chan struct{})}
	t.mu.Lock()
	t.waiting = append(t.waiting, turn)
	t.next()
	t.mu.Unlock()
	give = func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		delete(t.running, customer)
		t.next()
	}
	select {
	case <-turn.given:
		return give
	case <-ctx.Done():
	}
	t.mu.Lock()
	at := slices.Index(t.waiting, turn)
	if at >= 0 {
		t.waiting = slices.Delete(t.waiting, at, at+1)
	}
	t.mu.Unlock()
	if at < 0 { // given in the same moment
		give()
	}
	return nil
}

func (t *mailBackTurns) next() {
	if t.running == nil {
		t.running = map[int]bool{}
	}
	t.waiting = slices.DeleteFunc(t.waiting, func(turn *mailBackTurn) bool {
		if len(t.running) >= t.places || t.running[turn.customer] {
			return false
		}
		t.running[turn.customer] = true
		close(turn.given)
		return true
	})
}

// mailBackShares counts what jobs remember: together, and for each domain,
// customer and person.
var mailBackShares sync.Map // string -> *atomic.Int64

func mailBackShare(key string) *atomic.Int64 {
	share, _ := mailBackShares.LoadOrStore(key, new(atomic.Int64))
	return share.(*atomic.Int64)
}

type mailBackShared struct {
	held *atomic.Int64
	part int64 // of what all may hold together: 2 is a half
}

func (j *mailBackJob) share() {
	j.shared = []mailBackShared{{mailBackShare("all"), 1}, {mailBackShare(fmt.Sprintf("customer %d", j.customer)), 2},
		{mailBackShare(fmt.Sprintf("person %d", j.person)), 2}, {mailBackShare(fmt.Sprintf("domain %d", j.domainID)), 3}}
}

// grow counts what the job remembers; less is given back.
func (j *mailBackJob) grow(by int64) error {
	j.entries.Add(by)
	full := false
	for _, one := range j.shared {
		full = one.held.Add(by) > mailBackEntriesMost/one.part || full
	}
	if full && by > 0 {
		return mailNightFail(transport.MailBackCodeBusy, "the comparisons hold the most messages they may, on this server or for this customer")
	}
	return nil
}

// mailBackStarted remembers when comparisons were started, for each customer
// and person.
var mailBackStarted = map[string][]time.Time{}

// mailBackTooOften counts one more comparison, or says that there were too
// many. The book is locked by the caller.
func mailBackTooOften(job *mailBackJob, now time.Time) bool {
	for key, starts := range mailBackStarted {
		starts = slices.DeleteFunc(starts, func(at time.Time) bool { return now.Sub(at) > mailBackWindow || at.After(now) })
		if mailBackStarted[key] = starts; len(starts) == 0 {
			delete(mailBackStarted, key)
		}
	}
	keys := []string{fmt.Sprintf("customer %d", job.customer), fmt.Sprintf("person %d", job.person)}
	for _, key := range keys {
		if len(mailBackStarted[key]) >= mailBackLooksMost {
			return true
		}
	}
	for _, key := range keys {
		mailBackStarted[key] = append(mailBackStarted[key], now)
	}
	return false
}

// mailBackMakeWay ends the person's earlier comparison of the domain, and
// drops his lists beyond what one person keeps. When the book is full, what
// has ended goes: his own first, then the customer's, then the oldest. An
// open list of somebody else never goes. The book is locked by the caller.
func mailBackMakeWay(mine *mailBackJob) bool {
	type kept struct {
		job   *mailBackJob
		used  time.Time
		ended bool
		near  int
	}
	var own, ended []kept
	customers := 0
	drop := func(job *mailBackJob) {
		job.set(job.forget)
		delete(mailBackBook.jobs, job.id)
	}
	for _, job := range mailBackBook.jobs {
		job.mu.Lock()
		one := kept{job: job, used: job.used, ended: job.ended()}
		state, stopping := job.state, job.stop
		if job.person == mine.person && job.domainID == mine.domainID && (state == transport.MailBackWaiting || state == transport.MailBackComparing) {
			job.stop, stopping = true, true
			job.cancel()
		}
		job.mu.Unlock()
		switch {
		case one.ended:
			if job.person == mine.person {
				one.near = 2
			} else if job.customer == mine.customer {
				one.near = 1
			}
			ended = append(ended, one)
		case state == transport.MailBackReady && job.person == mine.person && job.domainID == mine.domainID:
			drop(job)
		default:
			if job.customer == mine.customer && !stopping {
				customers++
			}
			if state == transport.MailBackReady && job.person == mine.person {
				own = append(own, one)
			}
		}
	}
	oldest := func(a, b kept) int { return a.used.Compare(b.used) }
	slices.SortFunc(own, oldest)
	for len(own) >= mailBackListsMost {
		if own[0].job.customer == mine.customer {
			customers--
		}
		drop(own[0].job)
		own = own[1:]
	}
	slices.SortFunc(ended, func(a, b kept) int {
		if a.near != b.near {
			return b.near - a.near
		}
		return oldest(a, b)
	})
	for len(mailBackBook.jobs) >= mailBackJobsMost && len(ended) > 0 {
		drop(ended[0].job)
		ended = ended[1:]
	}
	return customers < mailBackListsMost && len(mailBackBook.jobs) < mailBackJobsMost
}
