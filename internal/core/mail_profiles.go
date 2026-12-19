package core

const (
	MailProfileCore      = "core-mail"
	MailProfileWebmail   = "webmail"
	MailProfileProtected = "protected-mail"
)

// MailProfileServiceIDs returns the immutable release policy for one managed
// mail profile. The returned slice is a copy so callers cannot widen the
// privileged plan at runtime. Its SMTP server is the one a setup installs for
// the seat (smtp_server_seat.go).
func MailProfileServiceIDs(profileID string) ([]string, bool) {
	var services []string
	smtp := SMTPServerForSeat(nil)
	switch profileID {
	case MailProfileCore:
		services = []string{smtp, "dovecot"}
	case MailProfileWebmail:
		services = []string{smtp, "dovecot", "nginx", "php-fpm", "roundcube"}
	case MailProfileProtected:
		services = []string{smtp, "dovecot", "rspamd"}
	default:
		return nil, false
	}
	return services, true
}

// MailProfileContainsService reports whether serviceID belongs to the exact
// compiled plan for profileID.
func MailProfileContainsService(profileID, serviceID string) bool {
	services, ok := MailProfileServiceIDs(profileID)
	if !ok {
		return false
	}
	for _, candidate := range services {
		if candidate == serviceID {
			return true
		}
	}
	return false
}
