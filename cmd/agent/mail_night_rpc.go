package main

import (
	"context"
	"errors"
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// mailNightMu: one copy at a time on the whole server; removing copies takes
// it too. Nothing of the mail store waits for it.
var mailNightMu sync.Mutex

// errMailNightBusy: a copy is being made or deleted at this moment. Nothing
// failed; whoever asked asks again in a moment.
var errMailNightBusy = errors.New("a mailbox is being copied right now; nothing was removed")

var mailNightToken = regexp.MustCompile(mailNightCopyName.String())

// MailNightMakeV1 makes one copy of one mailbox under a hidden name.
func (a *Agent) MailNightMakeV1(req *transport.MailNightMakeRequest, resp *transport.MailNightMakeResponse) error {
	if req == nil || resp == nil {
		return errors.New("mail copy request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "copying a mailbox for the night"); err != nil {
		return err
	}
	*resp = transport.MailNightMakeResponse{}
	refuse := func(f *mailNightFailure) {
		resp.Token = ""
		resp.Code, resp.Class, resp.Detail = f.code, transport.MailNightClassOf(f.code), f.detail
	}
	email, _, _, err := canonicalAgentMailbox(req.Account.Address)
	if err != nil || email != req.Account.Address || req.DomainID < 1 || req.AccountID < 1 ||
		(req.Kind != transport.MailNightKindNight && req.Kind != transport.MailNightKindPressed) {
		refuse(mailNightFail(transport.MailNightCodeInvalid, "the mailbox to copy was not named correctly"))
		return nil
	}
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), mailNightOneRunMinutes*time.Minute)
	defer cancel()
	mailNightAlone(refuse, func() error { return makeMailNight(ctx, req, resp) })
	resp.Seconds = time.Since(started).Seconds()
	return nil
}

// MailNightFinishV1 gives the copy that is ready its name, or removes it.
func (a *Agent) MailNightFinishV1(req *transport.MailNightFinishRequest, resp *transport.MailNightFinishResponse) error {
	if req == nil || resp == nil {
		return errors.New("mail copy request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "finishing a mailbox's copy"); err != nil {
		return err
	}
	*resp = transport.MailNightFinishResponse{}
	refuse := func(f *mailNightFailure) {
		resp.Kept = false
		resp.Code, resp.Class, resp.Detail = f.code, transport.MailNightClassOf(f.code), f.detail
	}
	if req.DomainID < 1 || req.AccountID < 1 || !mailNightToken.MatchString(req.Token) || strings.ContainsAny(req.Token, "/\n") ||
		(req.Keep && (req.Nights < transport.MailNightKeepMin || req.Nights > transport.MailNightKeepMax)) {
		refuse(mailNightFail(transport.MailNightCodeInvalid, "the copy to finish was not named correctly"))
		return nil
	}
	mailNightAlone(refuse, func() error { return finishMailNight(req, resp) })
	return nil
}

// MailNightFloorV1 keeps the disk floor between the nights: nothing is
// copied, and only copies the floor may take are deleted.
func (a *Agent) MailNightFloorV1(req *transport.MailNightFloorRequest, resp *transport.MailNightFloorResponse) error {
	if req == nil || resp == nil {
		return errors.New("mail copy request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "keeping room beside the mailboxes' copies"); err != nil {
		return err
	}
	*resp = transport.MailNightFloorResponse{}
	refuse := func(f *mailNightFailure) {
		resp.Code, resp.Class, resp.Detail = f.code, transport.MailNightClassOf(f.code), f.detail
	}
	mailNightAlone(refuse, func() error {
		var err error
		resp.Evicted, err = keepMailNightFloor()
		return err
	})
	return nil
}

// MailNightThinV1 deletes every copy of one mailbox but the newest, after the
// administrator confirmed it.
func (a *Agent) MailNightThinV1(req *transport.MailNightThinRequest, resp *transport.MailNightThinResponse) error {
	if req == nil || resp == nil {
		return errors.New("mail copy request and response are required")
	}
	if err := requireExpectedBuildCommit(req.ExpectedBuildCommit, "deleting a mailbox's older copies"); err != nil {
		return err
	}
	*resp = transport.MailNightThinResponse{}
	refuse := func(f *mailNightFailure) {
		resp.Code, resp.Class, resp.Detail = f.code, transport.MailNightClassOf(f.code), f.detail
	}
	if !validMailBackMailboxes(req.DomainID, []transport.MailBackMailbox{req.Mailbox}) {
		refuse(mailNightFail(transport.MailNightCodeInvalid, "the mailbox was not named correctly"))
		return nil
	}
	mailNightAlone(refuse, func() error { return thinMailNights(context.Background(), req, resp) })
	return nil
}

// mailNightAlone runs work while nothing else touches the copies, at the
// lowest priority, and turns how it ended into a reason.
func mailNightAlone(refuse func(*mailNightFailure), work func() error) {
	if !mailNightMu.TryLock() {
		refuse(mailNightFail(transport.MailNightCodeBusy, "another mailbox is being copied on this server"))
		return
	}
	defer mailNightMu.Unlock()
	quietly(func() {
		if err := work(); err != nil {
			refuse(mailNightFailureOf(err))
		}
	}, func(v any) {
		log.Printf("mail copy: an internal error ended it: %v", v)
		refuse(mailNightFail(transport.MailNightCodeFailed, "an internal error ended it"))
	})
}

// quietly runs work on a thread of its own with the lowest processor and
// disk priority; the thread ends with the work, so nothing else ever runs at
// that priority. The caller waits.
func quietly(work func(), failed func(any)) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			if v := recover(); v != nil {
				failed(v)
			}
		}()
		lowestThreadPriority()
		work()
	}()
	<-done
}
