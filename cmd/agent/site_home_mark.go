package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// The mark on a site's home (14 December 2026, D-053; docs/TENANT-ISOLATION.md
// 3b). A site's folder is named after its domain, so a request keyed by the
// name could reach a later site of the same name. CreateSite therefore
// writes, right after it makes the home and before anything else is made in
// it, a root-only mark on the home folder: the domain's id and the
// creation's request identity, as an extended attribute in the trusted
// namespace (only a process with CAP_SYS_ADMIN reads, writes or removes it;
// the site's account sees no such attribute and cannot set one; it goes with
// the folder and leaves nothing behind). Every removal of a home proves the
// mark: a creation's compensation removes a home only when the mark holds
// that creation's identity, a person's deletion only when it holds the
// domain's id. File access compares the request's domain id with it too. A
// home without the mark, or with another, is left as it is.
//
// Sitenin ev klasörüne yalnız root'un okuyup yazabildiği bir işaret konur:
// alan adının kimliği ve oluşturma isteğinin kimliği. Bir evi silen her adım
// ve dosya erişimi bu işareti kanıtlar; işareti tutmayan ev bırakılır.

// siteHomeMarkAttr is the extended attribute's name.
const siteHomeMarkAttr = "trusted.celikpanel.site"

// siteHomeMark is what the mark holds.
type siteHomeMark struct {
	DomainID int
	Creation string
}

// creationIdentityPattern: the Panel's creation request identity, 32 lower
// case hexadecimal digits (128 random bits).
var creationIdentityPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// validCreationIdentity says whether id is a creation request identity.
func validCreationIdentity(id string) bool {
	return creationIdentityPattern.MatchString(id)
}

func (m siteHomeMark) encode() string {
	return fmt.Sprintf("v1 domain=%d creation=%s", m.DomainID, m.Creation)
}

func parseSiteHomeMark(text string) (siteHomeMark, error) {
	fields := strings.Fields(text)
	if len(fields) != 3 || fields[0] != "v1" {
		return siteHomeMark{}, errors.New("the mark is not one this version writes")
	}
	var mark siteHomeMark
	domain, ok := strings.CutPrefix(fields[1], "domain=")
	if !ok {
		return siteHomeMark{}, errors.New("the mark names no domain")
	}
	id, err := strconv.Atoi(domain)
	if err != nil || id <= 0 || strconv.Itoa(id) != domain {
		return siteHomeMark{}, errors.New("the mark's domain is not an identity")
	}
	mark.DomainID = id
	creation, ok := strings.CutPrefix(fields[2], "creation=")
	if !ok || !validCreationIdentity(creation) {
		return siteHomeMark{}, errors.New("the mark's creation is not an identity")
	}
	mark.Creation = creation
	return mark, nil
}

// errSiteHomeMarkAbsent: the folder has no mark.
var errSiteHomeMarkAbsent = errors.New("the folder carries no site mark")

// errSiteHomeMarkForeign: the folder carries a mark of that name that this
// version did not write (only root can set one): it is not this site's.
var errSiteHomeMarkForeign = errors.New("the folder carries a site mark this version did not write")

// siteHomeProof is what a removal or an access change knows about a home.
type siteHomeProof int

const (
	// siteHomeAbsent: there is no folder at the site's home.
	siteHomeAbsent siteHomeProof = iota
	// siteHomeOurs: the folder's mark holds what the request proves.
	siteHomeOurs
	// siteHomeNoMark: the folder carries no mark (the owner's own folder).
	siteHomeNoMark
	// siteHomeOtherMark: the folder's mark holds another domain or creation.
	siteHomeOtherMark
	// siteHomeUnread: the mark could not be read.
	siteHomeUnread
)

// siteHomeKeptReason is the typed reason a kept home is named with
// (transport.SiteHomeKept*).
func (p siteHomeProof) keptReason() string {
	switch p {
	case siteHomeNoMark:
		return "no_mark"
	case siteHomeOtherMark:
		return "other_site"
	case siteHomeUnread:
		return "unreadable"
	}
	return ""
}

// proveSiteHome reads the mark of the home and compares it with the
// domain's id, and with the creation's identity when one is given.
func proveSiteHome(exists func(string) (bool, error), read func(string) (siteHomeMark, error), home string, domainID int, creation string) siteHomeProof {
	present, err := exists(home)
	if err != nil {
		return siteHomeUnread
	}
	if !present {
		return siteHomeAbsent
	}
	mark, err := read(home)
	switch {
	case errors.Is(err, errSiteHomeMarkAbsent):
		return siteHomeNoMark
	case errors.Is(err, errSiteHomeMarkForeign):
		return siteHomeOtherMark
	case err != nil:
		return siteHomeUnread
	case mark.DomainID != domainID:
		return siteHomeOtherMark
	case creation != "" && mark.Creation != creation:
		return siteHomeOtherMark
	}
	return siteHomeOurs
}
