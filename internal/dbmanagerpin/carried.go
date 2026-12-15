//go:build celikpanel_dbmanager_carried

package dbmanagerpin

// current: a carrying build reads the constants that deploy/dbmanager/carry
// wrote into carried_values.go from the verified pin. Without that file the
// carrying build does not compile, so a carrying build cannot answer
// "none" by accident; values that are not Valid answer "none".
func current() (Carried, bool) {
	c := Carried{ProgramSHA256: carriedProgramSHA256, MemoryMaxMiB: carriedMemoryMaxMiB, LargeAnswers: carriedLargeAnswers}
	if !c.Valid() {
		return Carried{}, false
	}
	return c, true
}

// version: the pin's version the carry step wrote beside the values.
func version() string { return carriedVersion }
