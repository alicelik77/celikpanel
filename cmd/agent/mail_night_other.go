//go:build !linux

package main

import (
	"context"
	"errors"

	"github.com/alicelik/celikpanel/internal/transport"
)

func lowestThreadPriority() {}

func makeMailNight(context.Context, *transport.MailNightMakeRequest, *transport.MailNightMakeResponse) error {
	return mailNightFail(transport.MailNightCodeUnsupported, "copies of mailboxes are made on Linux only")
}

func finishMailNight(*transport.MailNightFinishRequest, *transport.MailNightFinishResponse) error {
	return mailNightFail(transport.MailNightCodeUnsupported, "copies of mailboxes are made on Linux only")
}

func keepMailNightFloor() ([]transport.MailNightEvicted, error) { return nil, nil }

func thinMailNights(context.Context, *transport.MailNightThinRequest, *transport.MailNightThinResponse) error {
	return mailNightFail(transport.MailNightCodeUnsupported, "copies of mailboxes are kept on Linux only")
}

func heldMailNights([]int, []int) ([]transport.HeldItemInfo, error) { return nil, nil }

func removeHeldMailNights(int, int) (bool, error) {
	return false, errors.New("copies of mailboxes are kept on Linux only")
}
