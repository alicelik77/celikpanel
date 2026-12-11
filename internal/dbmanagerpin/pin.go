// Package dbmanagerpin answers one question for the Agent: which database
// tool program this build of CelikPanel carries (docs/DBMANAGER-JOIN-DESIGN.md
// §E.3, §E.4). It is the one seam slice S2a fills from the verified pin at
// release build; until then every build answers "none".
//
// Bu paket Ajan'ın tek sorusunu yanıtlar: bu CelikPanel derlemesi hangi
// veritabanı aracı programını taşır. S2a onu sürüm derlemesinde doğrulanmış
// sabitlemeden doldurur; o zamana kadar her derleme "yok" der.
package dbmanagerpin

// Carried is the program a build carries: the SHA-256 of the program file
// (compared with /opt/celikpanel/bin/celikdbmanager before every start), the
// memory figure the pinned release proves under the unit (MemoryMax=, and
// GOMEMLIMIT at 80 % of it) and the bound on large answers in flight the
// panel sets (-large-answers).
type Carried struct {
	ProgramSHA256 string
	MemoryMaxMiB  int
	LargeAnswers  int
}

// Current answers what this build carries; ok is false when it carries no
// program. Slice S1 ships no program and no pin, so it is always false here.
// S2a replaces this body with a read of the values its release build places
// beside this file (never link-time variables).
func Current() (carried Carried, ok bool) {
	return Carried{}, false
}

// Valid says whether carried values are usable: a 64-hex checksum, a memory
// figure in the sandbox family's range and a bound of 1 or 2.
func (c Carried) Valid() bool {
	if len(c.ProgramSHA256) != 64 || c.MemoryMaxMiB < 64 || c.MemoryMaxMiB > 65536 ||
		c.LargeAnswers < 1 || c.LargeAnswers > 2 {
		return false
	}
	for _, r := range c.ProgramSHA256 {
		if !('0' <= r && r <= '9' || 'a' <= r && r <= 'f') {
			return false
		}
	}
	return true
}
