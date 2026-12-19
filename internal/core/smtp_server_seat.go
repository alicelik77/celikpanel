package core

import "slices"

// The SMTP-server seat's one answer (D-055, slice S1). Every place on the
// panel side that asks "is a mail server CelikPanel manages installed here",
// "which one holds the seat" or "which one does a setup install for mail"
// asks it here, instead of naming postfix itself: the capabilities the
// screens read, the mail autoconfiguration, the mail DNS records of the first
// setup, the first setup's component lists and resolution of the seat, the
// mail profiles and the mail stack wiring after an install.
//
// Places that are Postfix's own (its units, owner commands, files, queue,
// management page, error codes and JSON fields) keep naming postfix. Guards
// and lists that already name both postfix and exim, and values written down
// (claim targets, step names, SQL, job and ledger values) are not asked here
// either: a removal guard counts what is on any mail server.
//
// mailSMTPServers are the SMTP servers CelikPanel manages mail for, in the
// order the seat is resolved: the first is the one a setup installs when none
// is installed. Postfix only. Exim's catalogue row stays closed
// (InstallDisabledReason) until its whole work is in main and checked on real
// systems (D-055); adding it to this list is part of that work.
//
// SMTP sunucusu koltuğunun tek cevabı: koltuğu kimin tuttuğu, kurulumun posta
// için neyi kurduğu ve CelikPanel'in hangi SMTP sunucusu için posta yönettiği
// burada sorulur. Bugün yalnız Postfix.
var mailSMTPServers = []string{"postfix"}

// MailSMTPServers lists the SMTP servers CelikPanel manages mail for, in the
// order the seat is resolved (a copy).
func MailSMTPServers() []string {
	return slices.Clone(mailSMTPServers)
}

// ManagesMailFor reports whether CelikPanel manages mail for the SMTP server
// id (a component id).
func ManagesMailFor(id string) bool {
	return slices.Contains(mailSMTPServers, id)
}

// SMTPServerSeatHolder answers which SMTP server holds the SMTP-server seat
// here: the first installed one CelikPanel manages mail for, or "" when none
// is installed. isInstalled may be nil (nothing is known to be installed).
func SMTPServerSeatHolder(isInstalled func(id string) bool) string {
	if isInstalled == nil {
		return ""
	}
	for _, id := range mailSMTPServers {
		if isInstalled(id) {
			return id
		}
	}
	return ""
}

// SMTPServerForSeat is the SMTP server that fills the seat: the one that
// holds it here, or, when none does, the one a setup installs for it. A plan
// that does not read the server (the first setup's component lists, the mail
// profiles) passes nil.
func SMTPServerForSeat(isInstalled func(id string) bool) string {
	if holder := SMTPServerSeatHolder(isInstalled); holder != "" {
		return holder
	}
	return mailSMTPServers[0]
}
