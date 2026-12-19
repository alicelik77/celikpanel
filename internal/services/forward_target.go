package services

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/alicelik/celikpanel/internal/hostname"
)

// MaxForwardTargetLen is the longest forwarding or proxy target a site's web
// server file is written with.
const MaxForwardTargetLen = 2048

// NormalizeForwardTarget is the one check of a forwarding or proxy target
// before it reaches a web server's file: an absolute http or https address
// with a host, no user name, no fragment, no space or control character and
// none of the characters that end or extend a directive (ContainsNginxUnsafeScalar),
// before and after it is written in its normal form. The Agent applies it at
// every render (its trust boundary); the Panel applies it when a forwarding
// target is saved or a forwarding domain is created, so the person reads a
// sentence instead of a failed activation (19 December 2026).
//
// Moved here unchanged from cmd/agent/vhost_rpc.go so both sides call the
// same code.
func NormalizeForwardTarget(raw string) (string, error) {
	if raw == "" ||
		raw != strings.TrimSpace(raw) ||
		len(raw) > MaxForwardTargetLen ||
		ContainsNginxUnsafeScalar(raw) {
		return "", fmt.Errorf("forwarding target is invalid")
	}
	target, err := url.Parse(raw)
	if err != nil ||
		target.Opaque != "" ||
		target.User != nil ||
		target.Host == "" ||
		target.Fragment != "" {
		return "", fmt.Errorf("forwarding target must be an absolute HTTP or HTTPS URL")
	}
	target.Scheme = strings.ToLower(target.Scheme)
	if target.Scheme != "http" && target.Scheme != "https" {
		return "", fmt.Errorf("forwarding target must use HTTP or HTTPS")
	}

	host := strings.ToLower(strings.TrimSuffix(target.Hostname(), "."))
	if host == "" {
		return "", fmt.Errorf("forwarding target hostname is invalid")
	}
	if net.ParseIP(host) == nil {
		if err := hostname.Validate(host); err != nil {
			return "", fmt.Errorf("forwarding target hostname is invalid")
		}
	}
	port := target.Port()
	if port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number <= 0 || number > 65535 {
			return "", fmt.Errorf("forwarding target port is invalid")
		}
		target.Host = net.JoinHostPort(host, port)
	} else if strings.Contains(host, ":") {
		target.Host = "[" + host + "]"
	} else {
		target.Host = host
	}

	normalized := target.String()
	if len(normalized) > MaxForwardTargetLen || ContainsNginxUnsafeScalar(normalized) {
		return "", fmt.Errorf("forwarding target contains unsafe nginx syntax")
	}
	return normalized, nil
}

// ContainsNginxUnsafeScalar reports a value that could end or extend a web
// server directive when written into it unquoted: a space or control
// character, ; { } quotes, $, backquote or backslash.
func ContainsNginxUnsafeScalar(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return true
		}
		switch r {
		case ';', '{', '}', '"', '\'', '$', '`', '\\':
			return true
		}
	}
	return false
}
