package support

import (
	"context"
	"errors"
	"slices"
	"time"
)

// The mail worker. A report is stored first and mailed about after; nobody waits for the mail server.
// Attempts and times are in the records, so a restart loses nothing.

// retryAfter are the waits after the first failures; later ones are retryLater. After giveUpAfter since
// the first try the desk says that the mail did not go; the report itself is there all the time.
var retryAfter = []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour, 3 * time.Hour}

const (
	retryLater  = 3 * time.Hour
	giveUpAfter = 7 * 24 * time.Hour
	noticeEvery = 24 * time.Hour
)

func waitAfter(attempts int) time.Duration {
	if attempts <= len(retryAfter) {
		return retryAfter[attempts-1]
	}
	return retryLater
}

func (s *Server) poke() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// background sends the mails, deletes what is too old, and opens the data folder when it could not be
// used before. It returns when ctx ends, after the hand-over it is in.
func (s *Server) background(ctx context.Context) {
	for {
		t := time.NewTimer(s.pass(ctx))
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-s.wake:
			t.Stop()
		case <-t.C:
		}
	}
}

// pass does everything that is due and says how long until the next look.
func (s *Server) pass(ctx context.Context) time.Duration {
	const longest = time.Minute
	if !s.openStore() {
		return longest
	}
	if now := s.now(); now.Sub(s.swept) >= time.Hour {
		s.swept = now
		n, err := s.store.expire(s.cfg.KeepClosedDays, s.cfg.KeepHeldDays)
		if n > 0 {
			s.events.count("expired")
		}
		if err != nil {
			s.events.count("expire_failed")
		}
	}
	s.store.saveRemembered()
	if !s.cfg.mailOK() {
		return longest
	}
	numbers, _ := s.store.due(s.now())
	for _, number := range numbers {
		if ctx.Err() != nil {
			return longest
		}
		s.deliver(number)
	}
	if ctx.Err() == nil && s.cfg.noticesOK() {
		s.noticeAboutHeld()
	}
	_, next := s.store.due(s.now())
	if next.IsZero() {
		return longest
	}
	return min(longest, max(time.Second, next.Sub(s.now())))
}

// deliver sends what is due of one report: the operator's notice, the answer to the reporter.
func (s *Server) deliver(number string) {
	rec, err := s.store.full(number)
	if err != nil {
		if !errors.Is(err, errNotFound) {
			s.events.count("damaged_record")
		}
		return
	}
	due := func(m mailState) bool { return m.State == mailWaiting && !m.NextTry.After(s.now()) }
	if due(rec.Mail) && s.cfg.noticesOK() {
		msg, err := s.buildNoticeOfReport(rec, s.now())
		s.handOver(number, "notice", s.cfg.To, msg, err, func(r *report) *mailState { return &r.Mail })
	}
	if due(rec.ReplyMail.mailState) {
		msg, err := s.buildReply(rec, s.now())
		s.handOver(number, "reply", rec.Email, msg, err, func(r *report) *mailState { return &r.ReplyMail.mailState })
	}
}

func (s *Server) handOver(number, what, to string, msg []byte, err error, of func(*report) *mailState) {
	now := s.now()
	if err == nil {
		err = s.mail.Send(s.cfg.SMTPUser, to, msg)
	}
	// The result goes onto the record as it is now: it may have been changed or deleted meanwhile.
	var after mailState
	result := func(r *report) {
		m := of(r)
		m.Attempts++
		m.LastTry = now.UTC().Truncate(time.Second)
		if m.FirstTry.IsZero() {
			m.FirstTry = m.LastTry
		}
		if err == nil {
			m.State, m.SentAt, m.NextTry, m.LastError = mailSent, m.LastTry, time.Time{}, ""
		} else {
			m.LastError = stageOf(err)
			if now.Sub(m.FirstTry) >= giveUpAfter {
				m.State, m.NextTry = mailFailed, time.Time{}
			} else {
				m.State, m.NextTry = mailWaiting, now.Add(waitAfter(m.Attempts)).UTC().Truncate(time.Second)
			}
		}
		after = *m
	}
	uerr := s.store.update(number, func(r *report) error { result(r); return nil })
	if uerr != nil && !errors.Is(uerr, errNotFound) && !errors.Is(uerr, errDamaged) {
		s.events.count("store_error")
		kept := after
		s.store.remember(number, func(r *report) { *of(r) = kept })
	}
	switch {
	case err == nil:
		s.events.count(what + "_sent")
	case after.State == mailFailed:
		s.events.count(what + "_given_up:" + stageOf(err))
	default:
		s.events.count(what + "_waiting:" + stageOf(err))
	}
}

// noticeAboutHeld sends one short mail when a suspicious report came after they were last looked at and
// after the last notice, at most once a day.
func (s *Server) noticeAboutHeld() {
	now := s.now()
	n := s.store.getNotice()
	if now.Sub(n.Sent) < noticeEvery || now.Before(s.noticeAt) {
		return
	}
	held := s.store.list(true)
	if !slices.ContainsFunc(held, func(e entry) bool { return e.Received.After(n.Seen) && e.Received.After(n.Sent) }) {
		return
	}
	msg, err := s.buildNoticeOfHeld(len(held), now)
	if err == nil {
		err = s.mail.Send(s.cfg.SMTPUser, s.cfg.To, msg)
	}
	if err != nil {
		s.noticeAt = now.Add(time.Hour)
		s.events.count("held_notice_waiting:" + stageOf(err))
		return
	}
	s.events.count("held_notice_sent")
	if s.store.setNotice(func(n *notice) { n.Sent = now.UTC() }) != nil {
		s.events.count("store_error")
	}
}
