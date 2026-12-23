//go:build !linux

package main

import (
	"context"

	"github.com/alicelik/celikpanel/internal/transport"
)

type noMailBackupEngine struct{ mailBackupEngine }

func installedMailBackupEngine() mailBackupEngine { return noMailBackupEngine{} }

func (noMailBackupEngine) state(context.Context) transport.MailEngineState {
	return transport.MailEngineState{Code: transport.MailEngineCodeUnsupported}
}

func (noMailBackupEngine) install(context.Context) error { return errMailBackLinux() }

func (noMailBackupEngine) endOldRuns() {}

func sendMailCopy(context.Context, mailBackupEngine, mailEngineRun, *transport.MailEngineRunRequest, []transport.MailEngineCopy) (transport.MailEngineCopy, bool, error) {
	return transport.MailEngineCopy{}, false, errMailBackLinux()
}

func fetchMailCopy(context.Context, mailBackupEngine, mailEngineRun, *transport.MailEngineRunRequest) error {
	return errMailBackLinux()
}

func markMailCopiesHere([]transport.MailEngineCopy, *transport.MailEngineRunRequest) error {
	return nil
}

var mailEngineFreeBytes = func(string) (int64, error) { return 1 << 40, nil }

func mailEngineCopyIsOf(context.Context, mailBackupEngine, mailEngineRun, string, transport.MailBackMailbox) error {
	return errMailBackLinux()
}
