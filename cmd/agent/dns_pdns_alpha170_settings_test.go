package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/pdnsmanagedconf"
)

// A server whose PowerDNS the published alpha.170 installed keeps that
// release's managed drop-in after the update: nothing rewrites it. Before this
// change the validator required the journal-mode line added on 17 Dec 2026,
// so every DNS change on such a server was refused after the update.

// alpha170ManagedPowerDNSConfig is the backend drop-in exactly as the
// published v0.1.0-alpha.170 renders it (git show
// v0.1.0-alpha.170:internal/pdnsmanagedconf/render.go, func Standalone) for
// one database path and one listen address.
func alpha170ManagedPowerDNSConfig(databasePath, address string) string {
	return "# Managed by CelikPanel; do not edit by hand.\n" +
		"launch=gsqlite3\n" +
		"gsqlite3-dnssec=yes\n" +
		"gsqlite3-database=" + databasePath + "\n" +
		"local-address=" + address + "\n" +
		"zone-cache-refresh-interval=0\n" +
		"webserver=no\n" +
		"api=no\n"
}

func TestManagedPowerDNSConfigAcceptsExactlyTheTwoManagedForms(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "pdns.sqlite3")
	current, err := pdnsmanagedconf.Standalone(databasePath, []string{"192.0.2.10"})
	if err != nil {
		t.Fatal(err)
	}
	earlier := alpha170ManagedPowerDNSConfig(databasePath, "192.0.2.10")
	rendered, err := pdnsmanagedconf.StandaloneWithoutJournalMode(databasePath, []string{"192.0.2.10"})
	if err != nil || string(rendered) != earlier {
		t.Fatalf("earlier renderer differs from alpha.170's bytes: %v\n%s", err, rendered)
	}
	if valid, journalSet := managedPowerDNSConfigForm(string(current), databasePath); !valid || !journalSet {
		t.Fatalf("this release's form: valid=%t journal=%t", valid, journalSet)
	}
	if managedPowerDNSConfigWithoutJournalMode(string(current), databasePath) {
		t.Fatal("this release's form reported as alpha.170's")
	}
	if !validManagedPowerDNSConfig(earlier, databasePath) {
		t.Fatal("alpha.170's managed form refused")
	}
	if !managedPowerDNSConfigWithoutJournalMode(earlier, databasePath) {
		t.Fatal("alpha.170's managed form not recognised as such")
	}
	const journal = "gsqlite3-pragma-journal-mode="
	for name, config := range map[string]string{
		"journal WAL added to alpha.170's form":        earlier + journal + "WAL\n",
		"journal empty added to alpha.170's form":      earlier + journal + "\n",
		"journal lowercase delete":                     earlier + journal + "delete\n",
		"journal twice":                                string(current) + journal + "DELETE\n",
		"journal twice on alpha.170's form":            earlier + journal + "DELETE\n" + journal + "DELETE\n",
		"journal WAL in this release's form":           strings.Replace(string(current), journal+"DELETE", journal+"WAL", 1),
		"journal emptied in this release's form":       strings.Replace(string(current), journal+"DELETE", journal, 1),
		"journal key in capitals":                      earlier + "GSQLITE3-PRAGMA-JOURNAL-MODE=DELETE\n",
		"incremental journal key":                      earlier + "gsqlite3-pragma-journal-mode+=DELETE\n",
		"alpha.170's form without webserver":           strings.Replace(earlier, "webserver=no\n", "", 1),
		"alpha.170's form with another database":       strings.Replace(earlier, databasePath, "/tmp/pdns.sqlite3", 1),
		"alpha.170's form with a foreign gsqlite3 key": earlier + "gsqlite3-pragma-synchronous=0\n",
	} {
		if validManagedPowerDNSConfig(config, databasePath) ||
			managedPowerDNSConfigWithoutJournalMode(config, databasePath) {
			t.Fatalf("%s accepted:\n%s", name, config)
		}
	}
}

// requireManagedDNSClusterReady is the gate of every zone publication, DNSSEC
// action, pair configuration and engine switch on PowerDNS.
func TestManagedDNSClusterReadyWithAlpha170Settings(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "pdns.sqlite3")
	prepareManagedDNSReadinessTest(t, databasePath)
	oldAuthority := legacyPowerDNSDurableAuthorityCheck
	legacyPowerDNSDurableAuthorityCheck = func(bool) error { return nil }
	t.Cleanup(func() { legacyPowerDNSDurableAuthorityCheck = oldAuthority })
	t.Setenv("CELIKPANEL_PDNS_DB", databasePath)
	if err := os.WriteFile(databasePath, []byte("sqlite"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := requireManagedDNSClusterReady(); err != nil {
		t.Fatalf("this release's settings: %v", err)
	}
	earlier := alpha170ManagedPowerDNSConfig(databasePath, "192.0.2.10")
	if err := os.WriteFile(dnsManagedConf, []byte(earlier), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := requireManagedDNSClusterReady(); err != nil {
		t.Fatalf("a server alpha.170 set up is not ready after the update: %v", err)
	}
	wal := earlier + "gsqlite3-pragma-journal-mode=WAL\n"
	if err := os.WriteFile(dnsManagedConf, []byte(wal), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := requireManagedDNSClusterReady(); err == nil ||
		!strings.Contains(err.Error(), "incomplete or ambiguous") {
		t.Fatalf("WAL journal mode = %v", err)
	}
}

// pdnsEarlierSettingsWire pins the two sentences as they travel; the Panel's
// test (cmd/panel dns_engine_named_rejection_test.go) pins the same text.
var pdnsEarlierSettingsWire = map[string]string{
	"repair":    "PowerDNS's database has side files (pdns.sqlite3-wal, -shm or -journal), so CelikPanel cannot prove its zones; nothing was changed and PowerDNS keeps answering. Its settings on this server, written by an earlier CelikPanel release, keep those files while it runs. The server owner runs Components > PowerDNS > Run auto-repair, which rewrites them and restarts PowerDNS, then starts the change again.",
	"no-repair": "PowerDNS's database has side files (pdns.sqlite3-wal, -shm or -journal), so CelikPanel cannot prove its zones; nothing was changed and PowerDNS keeps answering. Its settings on this server, written by an earlier CelikPanel release, keep those files while it runs. The switch to BIND or another DNS engine change is not possible on this server in this release; everything else keeps working.",
}

// Under alpha.170's settings PowerDNS keeps WAL, so the side files are there
// whenever it runs and the general sentence (restart PowerDNS, check one file
// is left) would not be true. The Agent names what does help: the repair that
// writes this release's settings and restarts PowerDNS, when that repair's own
// Agent gate passes; otherwise it says the engine change is not possible here.
func TestPowerDNSSideFilesUnderAlpha170SettingsNameTheTrueNextAction(t *testing.T) {
	if pdnsEarlierSettingsRepairSentence != pdnsEarlierSettingsWire["repair"] ||
		pdnsEarlierSettingsNoRepairSentence != pdnsEarlierSettingsWire["no-repair"] {
		t.Fatal("earlier-settings sentences drifted from the panel's wire text")
	}
	for _, sentence := range []string{
		pdnsEarlierSettingsRepairSentence, pdnsEarlierSettingsNoRepairSentence,
	} {
		if n := len([]rune(sentence)); n > 400 {
			t.Fatalf("sentence has %d runes; the panel keeps 400", n)
		}
		if strings.Contains(sentence, "systemctl") {
			t.Fatal("a sentence for alpha.170's settings still advises a restart")
		}
	}

	dir := t.TempDir()
	databasePath := filepath.Join(dir, "pdns.sqlite3")
	t.Setenv("CELIKPANEL_PDNS_DB", databasePath)
	oldManaged, oldRead := dnsManagedConf, dnsClusterReadFile
	oldAuthority := legacyPowerDNSMutationAuthorityCheck
	t.Cleanup(func() {
		dnsManagedConf, dnsClusterReadFile = oldManaged, oldRead
		legacyPowerDNSMutationAuthorityCheck = oldAuthority
	})
	dnsManagedConf = filepath.Join(dir, "celikpanel.conf")
	dnsClusterReadFile = os.ReadFile
	authorityCalls := 0
	var authority error
	legacyPowerDNSMutationAuthorityCheck = func(requireResolved bool) error {
		authorityCalls++
		if requireResolved {
			t.Fatal("the repair's gate is asked as the repair asks it (unresolved allowed)")
		}
		return authority
	}
	// A serving PowerDNS under its WAL default: -wal and -shm beside it.
	openLikePowerDNS(t, databasePath, "WAL")
	if _, err := os.Lstat(databasePath + "-wal"); err != nil {
		t.Fatalf("test premise: no -wal file: %v", err)
	}
	write := func(config string) {
		t.Helper()
		if err := os.WriteFile(dnsManagedConf, []byte(config), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sentenceFor := func(path string) string {
		t.Helper()
		err := requireNoPDNSDatabaseSidecars(path)
		if err == nil || !strings.Contains(err.Error(), "sidecar") {
			t.Fatalf("side files accepted: %v", err)
		}
		if got, want := dnsEngineSwitchIncompleteText(err), dnsEngineSwitchIncompleteNamedPrefix+operatorSentenceOf(err); got != want {
			t.Fatalf("switch text = %q, want %q", got, want)
		}
		return operatorSentenceOf(err)
	}

	write(alpha170ManagedPowerDNSConfig(databasePath, "192.0.2.10"))
	if got := sentenceFor(databasePath); got != pdnsEarlierSettingsRepairSentence {
		t.Fatalf("alpha.170 settings, repair available: %q", got)
	}
	authority = errDirectionalPowerDNSNeedsV3
	if got := sentenceFor(databasePath); got != pdnsEarlierSettingsNoRepairSentence {
		t.Fatalf("alpha.170 settings, repair refused: %q", got)
	}

	// This release's settings keep the general sentence: there the files
	// come from an unfinished write and a restart does clear them.
	authority = nil
	current, err := pdnsmanagedconf.Standalone(databasePath, []string{"192.0.2.10"})
	if err != nil {
		t.Fatal(err)
	}
	write(string(current))
	calls := authorityCalls
	if got := sentenceFor(databasePath); got != pdnsDatabaseSideFileSentence {
		t.Fatalf("this release's settings: %q", got)
	}
	if authorityCalls != calls {
		t.Fatal("the repair's gate was asked for this release's settings")
	}
	// Settings that are no managed form, or cannot be read, keep it too.
	write(alpha170ManagedPowerDNSConfig(databasePath, "192.0.2.10") + "loglevel=9\n")
	if got := sentenceFor(databasePath); got != pdnsDatabaseSideFileSentence {
		t.Fatalf("foreign settings: %q", got)
	}
	write(alpha170ManagedPowerDNSConfig(databasePath, "192.0.2.10"))
	dnsClusterReadFile = func(string) ([]byte, error) { return nil, errors.New("unreadable") }
	if got := sentenceFor(databasePath); got != pdnsDatabaseSideFileSentence {
		t.Fatalf("unreadable settings: %q", got)
	}
	dnsClusterReadFile = os.ReadFile
	// Only the live database: a candidate or backup beside it is no
	// PowerDNS runtime file.
	candidate := filepath.Join(dir, "candidate.sqlite3")
	openLikePowerDNS(t, candidate, "WAL")
	if got := sentenceFor(candidate); got != pdnsDatabaseSideFileSentence {
		t.Fatalf("candidate database: %q", got)
	}
}

// The narrow legacy secondary reconfiguration proves its rollback preimage is
// exact standalone managed state; on a server alpha.170 set up that preimage
// is alpha.170's drop-in.
func TestPDNSReconfigureRollbackAcceptsAlpha170ManagedPreimage(t *testing.T) {
	journal, fake := testPDNSReconfigureRecoveryJournal(t, 109)
	journal = clonePDNSReconfigureRecoveryJournal(journal)
	managed := testPDNSConfigSnapshot(
		dnsManagedConf, alpha170ManagedPowerDNSConfig(pdnsDBPath(), "192.0.2.10"),
		0o644, 0, 0,
	)
	replacePDNSReconfigureConfigSnapshot(&journal, fake, managed)
	proved, err := provePDNSPairSecondaryReconfigureRollbackWithOps(
		context.Background(), journal, fake.ops(),
	)
	if err != nil || !proved {
		t.Fatalf("alpha.170 preimage proof=%v err=%v", proved, err)
	}
	wal := testPDNSConfigSnapshot(
		dnsManagedConf,
		alpha170ManagedPowerDNSConfig(pdnsDBPath(), "192.0.2.10")+"gsqlite3-pragma-journal-mode=WAL\n",
		0o644, 0, 0,
	)
	replacePDNSReconfigureConfigSnapshot(&journal, fake, wal)
	if proved, err := provePDNSPairSecondaryReconfigureRollbackWithOps(
		context.Background(), journal, fake.ops(),
	); proved || err == nil {
		t.Fatalf("WAL preimage proof=%v err=%v", proved, err)
	}
}

// A switch to PowerDNS that an alpha.170 Agent left half done is rolled back
// by the updated Agent: the after-image on disk is alpha.170's drop-in.
func TestPDNSSwitchRecoveryRecognisesAlpha170AfterImage(t *testing.T) {
	useTestPDNSConfigPaths(t)
	t.Setenv("CELIKPANEL_PDNS_DB", filepath.Join(t.TempDir(), "pdns.sqlite3"))
	fake := newFakePDNSConfigFS(109)
	main := testPDNSConfigSnapshot(
		dnsMainConf,
		"# stock PowerDNS configuration\ninclude-dir="+filepath.Clean(filepath.Dir(dnsManagedConf))+"\n",
		0o640, 0, 109,
	)
	fake.state[filepath.Clean(dnsMainConf)] = fake.nextObservation(main)
	journal := dnsEngineSwitchJournal{ConfigBefore: fake.snapshots()}
	manifest := testPDNSOwnerManifest(t)
	current, err := pdnsmanagedconf.Standalone(pdnsDBPath(), []string{"192.0.2.10"})
	if err != nil {
		t.Fatal(err)
	}
	earlier, err := pdnsmanagedconf.StandaloneWithoutJournalMode(pdnsDBPath(), []string{"192.0.2.10"})
	if err != nil {
		t.Fatal(err)
	}
	interrupted := testPDNSConfigSnapshot(
		dnsManagedConf, alpha170ManagedPowerDNSConfig(pdnsDBPath(), "192.0.2.10"), 0o644, 0, 0,
	)
	fake.state[filepath.Clean(dnsManagedConf)] = fake.nextObservation(interrupted)
	ctx := context.Background()
	if _, err := pdnsConfigMutationFromJournalWithOps(
		ctx, fake.policy, manifest, journal, [][]byte{current}, fake.ops(),
	); err == nil {
		t.Fatal("test premise: this release's form alone recognised alpha.170's after-image")
	}
	mutation, err := pdnsConfigMutationFromJournalWithOps(
		ctx, fake.policy, manifest, journal, [][]byte{current, earlier}, fake.ops(),
	)
	if err != nil {
		t.Fatalf("alpha.170's after-image not recognised: %v", err)
	}
	if err := mutation.restoreOwnerAwareWithOps(ctx, fake.ops()); err != nil {
		t.Fatalf("rollback of alpha.170's after-image: %v", err)
	}
	if fake.state[filepath.Clean(dnsManagedConf)].Snapshot.Exists {
		t.Fatal("rollback left the interrupted drop-in")
	}
	// Anything else on disk is still refused.
	foreign := testPDNSConfigSnapshot(dnsManagedConf, "launch=bind\n", 0o644, 0, 0)
	fake.state[filepath.Clean(dnsManagedConf)] = fake.nextObservation(foreign)
	if _, err := pdnsConfigMutationFromJournalWithOps(
		ctx, fake.policy, manifest, journal, [][]byte{current, earlier}, fake.ops(),
	); err == nil {
		t.Fatal("foreign after-image accepted")
	}
	if _, err := pdnsConfigMutationFromJournalWithOps(
		ctx, fake.policy, manifest, journal, nil, fake.ops(),
	); err == nil {
		t.Fatal("no managed form accepted")
	}
}
