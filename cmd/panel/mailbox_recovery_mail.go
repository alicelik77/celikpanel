package main

import "github.com/alicelik/celikpanel/internal/languages"

// The four messages of mailbox recovery (alpha.130). Every value placed in
// them is checked by the caller: the addresses passed the validators, the
// links are built from the panel's own address and a URL-safe token, the
// host is the panel's certificate name.
//
// Posta kutusu kurtarmanın dört iletisi. İçine giren her değer çağıranca
// doğrulanmıştır.

type mailboxRecoveryMailKind int

const (
	// To the recovery address: confirm that it may reset the mailbox.
	mailboxRecoveryMailConfirm mailboxRecoveryMailKind = iota
	// To the recovery address: the reset link.
	mailboxRecoveryMailReset
	// To the mailbox: a recovery address is now active.
	mailboxRecoveryMailActivated
	// To the mailbox: its password was reset with a recovery link.
	mailboxRecoveryMailWasReset
)

type mailboxRecoveryMail struct {
	kind        mailboxRecoveryMailKind
	lang        string
	host        string
	mailbox     string
	masked      string // the recovery address as the mailbox is shown it
	link        string
	requestPage string
}

// mailboxRecoveryMailText returns the subject and the body; the words are in
// internal/languages/texts.
func mailboxRecoveryMailText(m mailboxRecoveryMail) (string, string) {
	key := "mailbox."
	switch m.kind {
	case mailboxRecoveryMailConfirm:
		key += "confirm"
	case mailboxRecoveryMailReset:
		key += "reset"
	case mailboxRecoveryMailActivated:
		key += "activated"
	default: // mailboxRecoveryMailWasReset
		key += "wasReset"
	}
	values := []string{"host", m.host, "mailbox", m.mailbox, "address", m.masked, "link", m.link, "page", m.requestPage}
	lang := accountMailLang(m.lang) // the kept one may not be offered now
	return languages.Text(lang, key+".subject", values...), languages.Text(lang, key+".body", values...)
}
