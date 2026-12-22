package support

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// What is plainly a secret is not stored: the form goes back to the visitor with everything kept and
// the line named. Only clear cases are looked for ("Password: wrong" on a screen is none); the page
// also asks people to leave secrets out.

const (
	secretPrivateKey = "private_key"
	secretLicence    = "licence_key"
	secretPassword   = "password"
	secretToken      = "token"
)

type secretHit struct {
	Field string
	Line  int // counted from 1
	Kind  string
}

var (
	privateKeyPattern = regexp.MustCompile(`(?i)-----\s*BEGIN [A-Z0-9 ]*PRIVATE KEY|PuTTY-User-Key-File|AGE-SECRET-KEY-1`)
	// A licence key of ours, a part of one, and the token inside an installed licence file.
	licencePattern = regexp.MustCompile(`(?i)\bCPK-[0-9a-f]{12,}|"?activation_token"?\s*[:=]\s*"?[0-9a-f]{16,}|celikpanel-operator-license-v1`)
	// name=value and name: value, where the name says what the value is.
	namedPattern = regexp.MustCompile(`(?i)(?:passwor[dt]|passwd|passphrase|\bpwd\b|parola|[şs][iİı]fre|api[ _-]?key|secret|token|(?:access|private|encryption|signing)[ _-]?key)[\p{L}\p{N}_]*["']?[ \t]*([=:])[ \t]*["']?([^\s"',;&]+)`)
	tokenPattern = regexp.MustCompile(`(?i:\bbearer\s+[a-z0-9._~+/=-]{16,}|authorization:\s*basic\s+[a-z0-9+/=]{8,})` +
		`|\bgh[pousr]_[A-Za-z0-9]{20,}|\bgithub_pat_\w{20,}|\bglpat-[\w-]{16,}|\bsk-[\w-]{16,}|\b[srp]k_(?:live|test)_\w{16,}|\bwhsec_\w{16,}` +
		`|\bxox[abprs]-[\w-]{10,}|\bAKIA[0-9A-Z]{16}\b|\bAIza[\w-]{30,}|\beyJ[\w-]{10,}\.eyJ[\w-]{10,}\.[\w-]+` +
		`|\$2[abxy]\$\d{2}\$[./A-Za-z0-9]{50,}|\$(?:1|5|6|y|gy|argon2id?)\$[./A-Za-z0-9$=,]{20,}`)
	// user:password@ in an address.
	addressPattern = regexp.MustCompile(`://[^/\s:@]+:([^@\s/]+)@`)
)

func findSecret(field, text string) *secretHit {
	for i, line := range strings.Split(text, "\n") {
		if kind := secretKind(line); kind != "" {
			return &secretHit{Field: field, Line: i + 1, Kind: kind}
		}
	}
	return nil
}

func secretKind(line string) string {
	switch {
	case privateKeyPattern.MatchString(line):
		return secretPrivateKey
	case licencePattern.MatchString(line):
		return secretLicence
	case tokenPattern.MatchString(line):
		return secretToken
	}
	for _, m := range namedPattern.FindAllStringSubmatch(line, -1) {
		if m[1] == "=" && !hiddenValue(m[2]) || m[1] == ":" && !hiddenValue(m[2]) && looksChosen(m[2]) {
			return secretPassword
		}
	}
	for _, m := range addressPattern.FindAllStringSubmatch(line, -1) {
		if !hiddenValue(m[1]) {
			return secretPassword
		}
	}
	return ""
}

// hiddenValue: the person, or the program that wrote the line, already left the value out.
func hiddenValue(v string) bool {
	if strings.Trim(v, "*•.…xX_-#") == "" || strings.ContainsAny(v[:1], "<[{$%(") {
		return true
	}
	switch strings.ToLower(strings.Trim(v, ".!?)")) {
	case "hidden", "redacted", "removed", "gizli", "silindi", "null", "nil", "none", "empty", "true", "false", "yes", "no", "required":
		return true
	}
	return false
}

// looksChosen tells "password: Kx7!pq" from "password: wrong": a word of a sentence has no digit, no
// sign inside and no capital after its first letter.
func looksChosen(v string) bool {
	v = strings.TrimRight(v, ".!?):")
	if utf8.RuneCountInString(v) < 6 {
		return false
	}
	for i, r := range v {
		if unicode.IsDigit(r) || i > 0 && unicode.IsUpper(r) && v != strings.ToUpper(v) || !unicode.IsLetter(r) && r != '-' && r != '\'' && r != '’' {
			return true
		}
	}
	return false
}
