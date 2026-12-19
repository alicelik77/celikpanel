package main

import "strings"

// dpkg's Status has three words: what is wanted (install, hold, deinstall,
// purge, unknown), an error flag (ok, reinstreq) and the package's state
// (installed, config-files, half-configured, unpacked, ...).
//
// dpkgStatusInstalled is the Agent's one answer to "is this package present
// and usable": the flag is ok and the state is installed, whatever is wanted.
// A package the owner put on hold ("hold ok installed") or marked for removal
// without removing it yet ("deinstall ok installed") is installed and its
// program runs (19 Dec 2026). A half-installed package (half-configured,
// unpacked, an error flag of reinstreq) is not.
//
// dpkg'nin Status'u üç sözcüktür: istenen, hata bayrağı, durum. Bayrak ok ve
// durum installed ise paket kuruludur ve kullanılabilir; istenen ne olursa
// olsun (beklemeye alınmış, kaldırılmak üzere işaretlenmiş paket de).
func dpkgStatusInstalled(status string) bool {
	want, flag, state, ok := dpkgStatusFields(status)
	return ok && dpkgWantWords[want] && flag == "ok" && state == "installed"
}

// dpkgWantWords are the five words dpkg writes first.
var dpkgWantWords = map[string]bool{"install": true, "hold": true, "deinstall": true, "purge": true, "unknown": true}

// dpkgStatusFields splits a dpkg Status ("install ok installed").
func dpkgStatusFields(status string) (want, flag, state string, ok bool) {
	fields := strings.Fields(status)
	if len(fields) != 3 {
		return "", "", "", false
	}
	return fields[0], fields[1], fields[2], true
}

// dpkgStateWords are the states dpkg writes last.
var dpkgStateWords = []string{"installed", "not-installed", "config-files", "half-installed", "unpacked",
	"half-configured", "triggers-awaited", "triggers-pending"}

// dpkgStatusAnswerInstalled reads `dpkg-query -W -f '${Status}' NAME`. When
// the name matches more than one architecture dpkg writes the records with
// nothing between them ("install ok installedhold ok installed"); the
// package is present when one of them is installed.
// Ayraçsız birden çok kayıttan biri kuruluysa paket vardır.
func dpkgStatusAnswerInstalled(answer string) bool {
	fields := strings.Fields(answer)
	var record []string
	for i := 0; i < len(fields); i++ {
		word := fields[i]
		if len(record) == 2 {
			// The third word may carry the next record's first word.
			for _, state := range dpkgStateWords {
				if rest, glued := strings.CutPrefix(word, state); glued && rest != "" && dpkgWantWords[rest] {
					word = state
					fields[i] = rest
					i--
					break
				}
			}
		}
		record = append(record, word)
		if len(record) == 3 {
			if dpkgStatusInstalled(strings.Join(record, " ")) {
				return true
			}
			record = nil
		}
	}
	return false
}
