// Package dbmanagerpin answers one question for the Agent: which database
// tool program this build of CelikPanel carries (docs/DBMANAGER-JOIN-DESIGN.md
// §E.3, §E.4). A release build (make dist) verifies the pinned release and
// writes carried_values.go beside this file from the verified pin, then
// builds with the tag celikpanel_dbmanager_carried; every other build (make
// build, go test, a source install) answers "none".
//
// Bu paket Ajan'ın tek sorusunu yanıtlar: bu CelikPanel derlemesi hangi
// veritabanı aracı programını taşır. Sürüm derlemesi değerleri doğrulanmış
// sabitlemeden üretilen bir dosyayla doldurur; öteki her derleme "yok" der.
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
// program. The values come from the file the release build generates from
// the verified pin (carried.go, built only with the carrying tag), never
// from link-time variables.
func Current() (carried Carried, ok bool) {
	return current()
}

// Version is the carried release's version as the verified pin names it
// ("" in a build that carries none, or whose values are not Valid). The
// administrator's Components entry shows it (slice S3), and the Agent names
// it with the program it has proven, which decides whether the panel sends
// the tool the look (cmd/panel/dbmanager_look.go).
func Version() string {
	if _, ok := current(); !ok {
		return ""
	}
	return version()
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
