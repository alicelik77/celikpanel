package support

import (
	"crypto/sha256"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The ordinary signs of an automatic report. A report with a sign waits among the suspicious ones on
// the desk, never lost, and its sender is answered as always. The signs are few and narrow: an address
// of a page or a pasted error with web markup is what a real report holds, so only the person's own two
// answers are looked at, not the copied screen text.
const (
	signNoTicket = "no_ticket"    // the visitor's browser ran no script (or the script could not get a ticket)
	signLinks    = "links"        // many links
	signMarkup   = "markup"       // links written as web or forum code
	signSameText = "same_message" // the same long text as in another recent report
)

var (
	linkPattern   = regexp.MustCompile(`(?i)\b(?:https?|ftp)://`)
	markupPattern = regexp.MustCompile(`(?i)<\s*a\s[^>]*href|\[/?(?:url|link)\b[^\]\n]{0,200}\]`)
)

const (
	manyLinks   = 5
	longMessage = 40 // characters; short texts ("The panel does not open.") are the same from many people
)

func textSigns(f form) []string {
	var signs []string
	own := f.What + "\n" + f.Before
	if len(linkPattern.FindAllStringIndex(own, manyLinks)) >= manyLinks {
		signs = append(signs, signLinks)
	}
	if markupPattern.MatchString(own) {
		signs = append(signs, signMarkup)
	}
	return signs
}

func plainWords(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
}

// textPrint identifies a long text whatever its spacing, case and punctuation; zero for a short one.
func textPrint(f form) (sum [32]byte) {
	if words := plainWords(f.What); utf8.RuneCountInString(words) >= longMessage {
		sum = sha256.Sum256([]byte(words))
	}
	return sum
}
