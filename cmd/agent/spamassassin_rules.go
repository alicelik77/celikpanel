package main

import (
	"context"
	"log"
	"slices"
	"strings"
	"time"
)

// SpamAssassin's rules are renewed by the package's own daily timer, which the
// distributions leave switched off (23 Dec 2026, seen on Ubuntu 26.04). With
// the rules the package brings, ordinary mail got about 3 points too many
// wherever a block list refuses the server's resolver; the first renewal ends
// that.
//
// Read from the packages: Debian 12 and 13 and Ubuntu 24.04 and 26.04
// (SpamAssassin 4.0) ship the two units below. Ubuntu 22.04 (3.4.6) ships
// neither, only /etc/cron.daily/spamassassin, which does nothing until its
// owner sets CRON=1; nothing is done there.
//
// So when CelikPanel puts SpamAssassin's filter into Postfix's list and it was
// not there before, the timer is enabled and the first renewal is started. A
// filter that is already listed changes nothing: an owner who switches the
// timer off keeps it off (D-022). Switching it off with the package is the
// package's own work.
//
// SpamAssassin kurallarını paketin kendi günlük zamanlayıcısı yeniler;
// dağıtımlar onu kapalı bırakır. Filtre Postfix'in listesine ilk kez girdiğinde
// zamanlayıcı açılır ve ilk yenileme başlatılır. Filtre zaten listedeyse hiçbir
// şeye dokunulmaz.
const (
	spamAssassinRulesTimer   = "spamassassin-maintenance.timer"
	spamAssassinRulesRenewal = "spamassassin-maintenance.service"
)

// spamAssassinRulesBound bounds the three short systemctl calls together.
const spamAssassinRulesBound = 30 * time.Second

// spamAssassinSystemctl is the one way this file asks or changes systemd.
var spamAssassinSystemctl = func(ctx context.Context, args ...string) ([]byte, error) {
	systemctl, err := serviceMutationSystemctlResolver()
	if err != nil {
		return nil, err
	}
	return runServiceMutationCombinedOutput(ctx, systemctl, args...)
}

// spamAssassinNewlyListed: this wiring put SpamAssassin's filter into
// smtpd_milters, and no entry of it, under any name CelikPanel has written,
// was there before.
func spamAssassinNewlyListed(written milterChainUndo, spam string) bool {
	if spam == "" || spam == rspamdMilter {
		return false
	}
	for _, before := range written.mainBefore {
		if before.name != "smtpd_milters" {
			continue
		}
		for _, entry := range milterEntries(before.value) {
			if slices.Contains([]string{spam, packagedSpamassMilter, legacySpamassMilter}, entry) {
				return false
			}
		}
		return true
	}
	return false
}

// renewSpamAssassinRulesOnFirstWiring is called once the list is written. It
// waits for no renewal and never fails the wiring; the note is empty unless
// something could not be done.
func renewSpamAssassinRulesOnFirstWiring(parent context.Context, written milterChainUndo, spam string) string {
	if !spamAssassinNewlyListed(written, spam) {
		return ""
	}
	ctx, cancel := context.WithTimeout(parent, spamAssassinRulesBound)
	defer cancel()
	var failed []string
	try := func(couldNot string, args ...string) string {
		out, err := spamAssassinSystemctl(ctx, args...)
		if err == nil {
			return strings.TrimSpace(string(out))
		}
		reason := err.Error()
		if text := strings.TrimSpace(firstLine(string(out))); text != "" {
			reason += ": " + text
		}
		failed = append(failed, couldNot+" ("+reason+")")
		return ""
	}
	// A unit that does not exist answers not-found, not an error.
	load := try("the state of "+spamAssassinRulesTimer+" could not be read",
		"show", "-p", "LoadState", "--value", spamAssassinRulesTimer)
	if len(failed) == 0 {
		if load != "loaded" {
			log.Printf("SpamAssassin rules: %s is %s; it was left as it is and no renewal was started", spamAssassinRulesTimer, load)
			return ""
		}
		try(spamAssassinRulesTimer+" could not be enabled", "enable", "--now", spamAssassinRulesTimer)
		try("the first renewal could not be started", "start", "--no-block", spamAssassinRulesRenewal)
	}
	if len(failed) == 0 {
		log.Printf("SpamAssassin rules: %s was enabled and the first renewal was started; CelikPanel does this only when the filter enters Postfix's list", spamAssassinRulesTimer)
		return ""
	}
	return "SpamAssassin filters mail, but the daily renewal of its rules was not fully switched on: " + strings.Join(failed, " and ") +
		". CelikPanel does not try again by itself; the server owner runs: systemctl enable --now " + spamAssassinRulesTimer +
		" && systemctl start " + spamAssassinRulesRenewal
}
