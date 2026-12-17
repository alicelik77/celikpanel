package main

import "testing"

// Beta-1 lab, 17 Dec 2026: an install the Agent held for the administrator's
// confirmation was recorded in Recent activity as "could not install".
func TestAnInstallWaitingForConfirmationIsNotRecordedAsAFailure(t *testing.T) {
	for _, c := range []struct {
		name, audit string
		result      serviceOperationResult
		want        string
	}{
		{"waits", "service.install.failed:php-fpm", serviceOperationResult{"install_refusal": "INSTALL_NEEDS_CONFIRMATION"}, "service.install.confirmation:php-fpm"},
		{"vendor refusal", "service.install.failed:php-fpm", serviceOperationResult{"install_refusal": "INSTALL_VENDOR_REPLACEMENT_REFUSED"}, "service.install.failed:php-fpm"},
		{"plain failure", "service.install.failed:php-fpm", serviceOperationResult{"success": false}, "service.install.failed:php-fpm"},
		{"no result", "service.install.failed:php-fpm", nil, "service.install.failed:php-fpm"},
		{"other action", "service.uninstall.failed:php-fpm", serviceOperationResult{"install_refusal": "INSTALL_NEEDS_CONFIRMATION"}, "service.uninstall.failed:php-fpm"},
		{"recovered", "service.install.recovered.failed:php-fpm", serviceOperationResult{"install_refusal": "INSTALL_NEEDS_CONFIRMATION"}, "service.install.recovered.failed:php-fpm"},
	} {
		if got := serviceOperationFailureAudit(c.audit, c.result); got != c.want {
			t.Fatalf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
