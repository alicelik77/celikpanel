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
	if !mailNightMu.TryLock() {
		refuse(mailNightFail(transport.MailNightCodeBusy, "another mailbox is being copied on this server"))
		return nil
	}
	defer mailNightMu.Unlock()
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), mailNightOneRunMinutes*time.Minute)
	defer cancel()
	quietly(func() {
		if err := makeMailNight(ctx, req, resp); err != nil {
			refuse(mailNightFailureOf(err))
		}
	}, func(v any) {
		log.Printf("mail copy: an internal error ended it: %v", v)
		refuse(mailNightFail(transport.MailNightCodeFailed, "an internal error ended it"))
	})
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
	if !mailNightMu.TryLock() {
		refuse(mailNightFail(transport.MailNightCodeBusy, "another mailbox is being copied on this server"))
		return nil
	}
	defer mailNightMu.Unlock()
	quietly(func() {
		if err := finishMailNight(req, resp); err != nil {
			refuse(mailNightFailureOf(err))
		}
	}, func(v any) {
		log.Printf("mail copy: an internal error ended it: %v", v)
		refuse(mailNightFail(transport.MailNightCodeFailed, "an internal error ended it"))
	})
	return nil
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
