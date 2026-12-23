//go:build !linux

package main

import (
	"context"
	"os"

	"github.com/alicelik/celikpanel/internal/transport"
)

func (maildirNightMaker) makeTree(context.Context, string, *os.File) (mailNightTree, error) {
	return mailNightTree{}, mailNightFail(transport.MailNightCodeUnsupported, "copies of mailboxes are made on Linux only")
}
