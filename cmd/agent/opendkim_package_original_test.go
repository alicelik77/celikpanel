package main

import (
	"crypto/md5" //nolint:gosec // compared with dpkg's and pacman's MD5 records
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Bag 1 (16 Dec 2026): a newly installed Debian 13 server kept the opendkim
// package's untouched /etc/opendkim.conf as "changed by hand", so OpenDKIM
// listened only on its unix socket and every outgoing message left unsigned.

// debian13OpenDKIMConfMD5 is the MD5 dpkg records for /etc/opendkim.conf of
// Debian 13's opendkim 2.11.0~beta2-9.1+b1 (`dpkg-query -W -f='${Conffiles}'
// opendkim`); the fixture is that file, unpacked from the package with
// `dpkg-deb -x` (not taken from any server).
const debian13OpenDKIMConfMD5 = "5ad260d06704f44102594fa2b71d2681"

func debian13OpenDKIMConf(t *testing.T) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "opendkim", "debian13-opendkim-2.11.0-beta2-9.1+b1.conf"))
	if err != nil {
		t.Fatal(err)
	}
	if md5Hex(raw) != debian13OpenDKIMConfMD5 {
		t.Fatalf("the fixture is not the package's file (md5 %s)", md5Hex(raw))
	}
	return raw
}

func md5Hex(raw []byte) string {
	sum := md5.Sum(raw) //nolint:gosec
	return hex.EncodeToString(sum[:])
}

type recordAnswer struct {
	out string
	err error
}

// packageRecordHost answers the package manager's queries; everything else is
// the OpenDKIM host.
type packageRecordHost struct {
	*opendkimHost
	answers map[string]recordAnswer
}

func (p *packageRecordHost) run(name string, args ...string) ([]byte, error) {
	call := name + " " + strings.Join(args, " ")
	if answer, ok := p.answers[call]; ok {
		p.calls = append(p.calls, call)
		return []byte(answer.out), answer.err
	}
	return p.opendkimHost.run(name, args...)
}

// dpkgRecord is what dpkg answers for path owned by opendkim with md5sum.
func dpkgRecord(path, md5sum string) map[string]recordAnswer {
	return map[string]recordAnswer{
		"dpkg-query -S -- " + path:                    {out: "opendkim: " + path + "\n"},
		"dpkg-query -W -f ${Conffiles}\n -- opendkim": {out: " /etc/default/opendkim 1f6ad5a33bf52a0b1f4b1d2fb0a3f6a1\n " + path + " " + md5sum + "\n /etc/init.d/opendkim 4b4c0e0f3b0f8f4f0e5b0d8a8e0f7c6d\n"},
	}
}

func readOrEmpty(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(raw)
}

func fileThere(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// The package's original with a matching record is replaced through the
// checked path: bound, no pending text, the original kept once beside it.
// The pending text an earlier start left (the wrong classification) goes.
func TestPackageOriginalOpenDKIMConfIsReplacedAndBound(t *testing.T) {
	h, layout := installOpenDKIMHost(t, aptLayout(t))
	original := debian13OpenDKIMConf(t)
	if err := os.WriteFile(layout.confPath, original, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout.confPath+opendkimPendingSuffix, []byte(renderOpenDKIMConf(layout)), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &packageRecordHost{opendkimHost: h, answers: dpkgRecord(layout.confPath, debian13OpenDKIMConfMD5)}
	markedBeforeRename := false
	savedRename := opendkimConfRename
	t.Cleanup(func() { opendkimConfRename = savedRename })
	opendkimConfRename = func(from, to string) error {
		markedBeforeRename = openDKIMRestartIsOwed() && readOrEmpty(layout.confPath+opendkimPackageOriginalSuffix) == string(original)
		return os.Rename(from, to)
	}
	state, note := reconcileOpenDKIMConf(p.run, layout)
	if state != mailSigningBound || !strings.Contains(note, "the package's file is kept in "+layout.confPath+opendkimPackageOriginalSuffix) {
		t.Fatalf("state %s note %q", state, note)
	}
	if got := readOrEmpty(layout.confPath); got != renderOpenDKIMConf(layout) {
		t.Fatalf("file:\n%s", got)
	}
	if !markedBeforeRename {
		t.Fatal("the copy and the owed restart were not both in place before the file was replaced")
	}
	if got := readOrEmpty(layout.confPath + opendkimPackageOriginalSuffix); got != string(original) {
		t.Fatal("the package's original was not kept beside the file")
	}
	if fileThere(layout.confPath + opendkimPendingSuffix) {
		t.Fatal("the pending text stayed beside a file that is not the owner's")
	}
	if h.restarts() != 1 || openDKIMRestartIsOwed() {
		t.Fatalf("restarts %d owed %v", h.restarts(), openDKIMRestartIsOwed())
	}
	check := -1
	for i, call := range h.calls {
		if call == "opendkim -n -x "+layout.confPath+opendkimCandidateSuffix {
			check = i
		}
	}
	if check < 0 {
		t.Fatal("the new text was not checked before use")
	}
	signing := decideMailSigning(mailSigningInputs{confState: state, confNote: note, confPath: layout.confPath})
	if signing.State != mailSigningBound {
		t.Fatalf("signing %+v", signing)
	}
	// Run again: nothing to do; the copy is never written again.
	if err := os.WriteFile(layout.confPath+opendkimPackageOriginalSuffix, []byte("kept by the owner\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	h.calls = nil
	if state, note := reconcileOpenDKIMConf(p.run, layout); state != mailSigningBound || note != "" || h.restarts() != 0 {
		t.Fatalf("second run %s %q restarts %d", state, note, h.restarts())
	}
	if err := os.WriteFile(layout.confPath, original, 0o644); err != nil {
		t.Fatal(err)
	}
	// Correction round (review L1): the line does not say the package's file
	// is kept in a file that holds something else.
	if state, note := reconcileOpenDKIMConf(p.run, layout); state != mailSigningBound ||
		!strings.Contains(note, "was already there and was left as it is") || strings.Contains(note, "is kept in") {
		t.Fatalf("third run %s %q", state, note)
	}
	if got := readOrEmpty(layout.confPath + opendkimPackageOriginalSuffix); got != "kept by the owner\n" {
		t.Fatal("a copy already beside the file was overwritten")
	}
	// A copy that already holds the package's bytes: it is kept in it.
	if err := os.WriteFile(layout.confPath+opendkimPackageOriginalSuffix, original, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout.confPath, original, 0o644); err != nil {
		t.Fatal(err)
	}
	if state, note := reconcileOpenDKIMConf(p.run, layout); state != mailSigningBound || !strings.Contains(note, "the package's file is kept in") {
		t.Fatalf("fourth run %s %q", state, note)
	}
}

// OpenDKIM does not start with CelikPanel's text: the package's original is
// what is put back, OpenDKIM runs with it, and the note says mail is unsigned
// (never "signed as before").
func TestPackageOriginalIsPutBackWhenOpenDKIMDoesNotStart(t *testing.T) {
	h, layout := installOpenDKIMHost(t, aptLayout(t))
	original := debian13OpenDKIMConf(t)
	if err := os.WriteFile(layout.confPath, original, 0o644); err != nil {
		t.Fatal(err)
	}
	h.startsWith = func(string) bool { return readOrEmpty(layout.confPath) == string(original) }
	p := &packageRecordHost{opendkimHost: h, answers: dpkgRecord(layout.confPath, debian13OpenDKIMConfMD5)}
	state, note := reconcileOpenDKIMConf(p.run, layout)
	if state != mailSigningFailed || !strings.Contains(note, "package's own file was put back") || !strings.Contains(note, "unsigned") ||
		strings.Contains(note, "signed as before") {
		t.Fatalf("state %s note %q", state, note)
	}
	if readOrEmpty(layout.confPath) != string(original) || !h.active || openDKIMRestartIsOwed() {
		t.Fatalf("not put back: active %v owed %v", h.active, openDKIMRestartIsOwed())
	}
	// ConfigureDKIMSigning's path: kept once after the check, put back the same way.
	h.calls = nil
	next := []byte(renderOpenDKIMConf(layout))
	h.refuseNew = true
	if err := os.Remove(layout.confPath + opendkimPackageOriginalSuffix); err != nil {
		t.Fatal(err)
	}
	if _, err := installCheckedOpenDKIMConf(h.run, layout.confPath, next, original); err == nil || fileThere(layout.confPath+opendkimPackageOriginalSuffix) {
		t.Fatalf("a refused text changed something: %v, copy %v", err, fileThere(layout.confPath+opendkimPackageOriginalSuffix))
	}
	h.refuseNew = false
	if held, err := installCheckedOpenDKIMConf(h.run, layout.confPath, next, original); err != nil || !held {
		t.Fatalf("held %v err %v", held, err)
	}
	if readOrEmpty(layout.confPath+opendkimPackageOriginalSuffix) != string(original) || readOrEmpty(layout.confPath) != string(next) {
		t.Fatal("the original was not kept, or the new text is not in place")
	}
	err := restartOpenDKIMOrPutBack(h.run, layout.confPath, original, true, true, true)
	if err == nil || !strings.Contains(err.Error(), "package's own file was put back") || strings.Contains(err.Error(), "signed as before") {
		t.Fatalf("put back: %v", err)
	}
	if readOrEmpty(layout.confPath) != string(original) || !h.active {
		t.Fatal("the package's original is not back")
	}
}

// Only a proven match counts: a query that fails, a record with another hash,
// or the original with one byte changed keep the file as before (kept and
// reported; the notice now says that mail leaves unsigned, never who changed
// it).
func TestPackageOriginalIsNotProvenWithoutTheRecord(t *testing.T) {
	original := debian13OpenDKIMConf(t)
	changed := append([]byte{}, original...)
	changed[len(changed)-2] ^= 0x01
	for name, c := range map[string]struct {
		content []byte
		answers func(path string) map[string]recordAnswer
	}{
		"query fails": {original, func(path string) map[string]recordAnswer {
			answers := dpkgRecord(path, debian13OpenDKIMConfMD5)
			answers["dpkg-query -S -- "+path] = recordAnswer{out: "opendkim: " + path + "\n", err: errors.New("exit status 2")}
			return answers
		}},
		"conffiles query fails": {original, func(path string) map[string]recordAnswer {
			answers := dpkgRecord(path, debian13OpenDKIMConfMD5)
			answer := answers["dpkg-query -W -f ${Conffiles}\n -- opendkim"]
			answer.err = errors.New("exit status 1")
			answers["dpkg-query -W -f ${Conffiles}\n -- opendkim"] = answer
			return answers
		}},
		"no record":         {original, func(string) map[string]recordAnswer { return nil }},
		"another hash":      {original, func(path string) map[string]recordAnswer { return dpkgRecord(path, "0123456789abcdef0123456789abcdef") }},
		"one byte changed":  {changed, func(path string) map[string]recordAnswer { return dpkgRecord(path, debian13OpenDKIMConfMD5) }},
		"not yet installed": {original, func(path string) map[string]recordAnswer { return dpkgRecord(path, "newconffile") }},
		"diverted": {original, func(path string) map[string]recordAnswer {
			a := dpkgRecord(path, debian13OpenDKIMConfMD5)
			a["dpkg-query -S -- "+path] = recordAnswer{out: "diversion by other from: " + path + "\nopendkim: " + path + "\n"}
			return a
		}},
		"two packages": {original, func(path string) map[string]recordAnswer {
			a := dpkgRecord(path, debian13OpenDKIMConfMD5)
			a["dpkg-query -S -- "+path] = recordAnswer{out: "opendkim, other: " + path + "\n"}
			return a
		}},
		"obsolete conffile": {original, func(path string) map[string]recordAnswer {
			a := dpkgRecord(path, debian13OpenDKIMConfMD5+" obsolete")
			return a
		}},
		"another file's hash": {original, func(path string) map[string]recordAnswer {
			a := dpkgRecord(path+".other", debian13OpenDKIMConfMD5)
			a["dpkg-query -S -- "+path] = recordAnswer{out: "opendkim: " + path + "\n"}
			return a
		}},
	} {
		t.Run(name, func(t *testing.T) {
			h, layout := installOpenDKIMHost(t, aptLayout(t))
			if err := os.WriteFile(layout.confPath, c.content, 0o644); err != nil {
				t.Fatal(err)
			}
			p := &packageRecordHost{opendkimHost: h, answers: c.answers(layout.confPath)}
			state, note := reconcileOpenDKIMConf(p.run, layout)
			if state != mailSigningConfKeptUnsigned || strings.Contains(note, "changed by") {
				t.Fatalf("state %s note %q", state, note)
			}
			if readOrEmpty(layout.confPath) != string(c.content) || h.restarts() != 0 || fileThere(layout.confPath+opendkimPackageOriginalSuffix) {
				t.Fatalf("the file was not kept as it was (restarts %d)", h.restarts())
			}
			if readOrEmpty(layout.confPath+opendkimPendingSuffix) != renderOpenDKIMConf(layout) {
				t.Fatal("CelikPanel's text is not beside the kept file")
			}
		})
	}
}

// The owner's own copy of the pending text over the file (what the server owner
// did on the real server) leaves the file equal to the wanted text and the
// pending text beside it: the next start ends clean.
func TestPendingTextGoesWhenTheFileIsAlreadyWanted(t *testing.T) {
	h, layout := installOpenDKIMHost(t, aptLayout(t))
	for _, path := range []string{layout.confPath, layout.confPath + opendkimPendingSuffix} {
		if err := os.WriteFile(path, []byte(renderOpenDKIMConf(layout)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	state, note := reconcileOpenDKIMConf(h.run, layout)
	if state != mailSigningBound || note != "" || h.restarts() != 0 {
		t.Fatalf("state %s note %q restarts %d", state, note, h.restarts())
	}
	if fileThere(layout.confPath + opendkimPendingSuffix) {
		t.Fatal("the pending text stayed")
	}
	if got := decideMailSigning(mailSigningInputs{confState: state, confNote: note, confPath: layout.confPath}); got.State != mailSigningBound || got.Detail != "" {
		t.Fatalf("signing %+v", got)
	}
	// A file the owner put under the pending name, not one of CelikPanel's texts, stays.
	if err := os.WriteFile(layout.confPath+opendkimPendingSuffix, []byte("# the owner's notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if state, _ := reconcileOpenDKIMConf(h.run, layout); state != mailSigningBound || readOrEmpty(layout.confPath+opendkimPendingSuffix) != "# the owner's notes\n" {
		t.Fatalf("state %s; the owner's file under the pending name was removed", state)
	}
}

// A real owner's file that does not listen where Postfix hands mail over signs
// nothing: the notice says that (who acts, the step, how it resumes), never
// "may still be signed for another customer's domain", and it is not "bound"
// even with the SenderMacro line the earlier notice advised.
func TestOwnersFileThatDoesNotServePostfixSaysMailIsUnsigned(t *testing.T) {
	h, layout := installOpenDKIMHost(t, aptLayout(t))
	owner := string(debian13OpenDKIMConf(t)) + "SenderMacro\t\t{auth_authen}\n"
	if err := os.WriteFile(layout.confPath, []byte(owner), 0o644); err != nil {
		t.Fatal(err)
	}
	state, note := reconcileOpenDKIMConf(h.run, layout)
	if state != mailSigningConfKeptUnsigned || !strings.Contains(note, "leaves without a DKIM signature") || !strings.Contains(note, opendkimSocket) ||
		!strings.Contains(note, "restarts the panel") || strings.Contains(note, "another") {
		t.Fatalf("state %s note %q", state, note)
	}
	if readOrEmpty(layout.confPath) != owner || h.restarts() != 0 || readOrEmpty(layout.confPath+opendkimPendingSuffix) != renderOpenDKIMConf(layout) {
		t.Fatal("the owner's file was changed, or CelikPanel's text is not beside it")
	}
	signing := decideMailSigning(mailSigningInputs{confState: state, confNote: note, confPath: layout.confPath, submitOpen: true})
	if signing.State != mailSigningConfKeptUnsigned || signing.Subject != layout.confPath {
		t.Fatalf("signing %+v", signing)
	}
	if observed, _ := observeOpenDKIMConf(h.run, layout); observed != mailSigningConfKeptUnsigned {
		t.Fatalf("observed %s", observed)
	}
	// On an OpenDKIM without SenderMacro the text put beside it is the one it accepts.
	h.supported = false
	if state, _ := reconcileOpenDKIMConf(h.run, layout); state != mailSigningConfKeptUnsigned ||
		readOrEmpty(layout.confPath+opendkimPendingSuffix) != string(desiredOpenDKIMConf(layout, false)) {
		t.Fatalf("without SenderMacro: %s", state)
	}
	// An owner's file that does serve Postfix keeps its earlier words.
	h.supported = true
	serving := renderOpenDKIMConfWithSocket(layout, opendkimSocket) + "SignatureAlgorithm\trsa-sha256\n"
	if err := os.WriteFile(layout.confPath, []byte(serving), 0o644); err != nil {
		t.Fatal(err)
	}
	if state, note := reconcileOpenDKIMConf(h.run, layout); state != mailSigningConfKept || !strings.Contains(note, "SenderMacro {auth_authen}") {
		t.Fatalf("a serving owner's file: %s %q", state, note)
	}
}

// What a kept file is judged to do, read as OpenDKIM reads it.
func TestOwnersOpenDKIMConfServesPostfixReading(t *testing.T) {
	tables := "KeyTable\t/x/keytable\nSigningTable\trefile:/x/signingtable\n"
	for name, c := range map[string]struct {
		text           string
		serves, judged bool
	}{
		"package original": {string(debian13OpenDKIMConf(t)), false, true},
		"panel text":       {renderOpenDKIMConf(opendkimLayout{trustAnchor: "/usr/share/dns/root.key"}), true, true},
		"all addresses":    {"Socket inet:8891\n" + tables, true, true},
		"localhost":        {"socket   INET:8891@LocalHost  # the panel's port\n" + tables, true, true},
		"bracketed":        {"Socket inet:08891@[127.0.0.1]\n" + tables, true, true},
		"every IPv4":       {"Socket inet:8891@0.0.0.0\n" + tables, true, true},
		"another port":     {"Socket inet:8892@127.0.0.1\n" + tables, false, true},
		"another address":  {"Socket inet:8891@192.0.2.1\n" + tables, false, true},
		"unix socket":      {"Socket local:/run/opendkim/opendkim.sock\n" + tables, false, true},
		"no socket":        {tables, false, true},
		"no tables":        {"Socket inet:8891@127.0.0.1\n", false, true},
		// Correction round (review S2): a Mode without "s" is not judged.
		"verify only":           {"Socket inet:8891@127.0.0.1\nMode v\n" + tables, false, false},
		"verify only elsewhere": {"Socket local:/run/x.sock\nmode V\n" + tables, false, false},
		"signs and verifies":    {"Socket inet:8891@127.0.0.1\nMode sv\n" + tables, true, true},
		"commented socket":      {"#Socket inet:8891@127.0.0.1\nSocket local:/run/x.sock\n" + tables, false, true},
		// Correction round (review L5): libmilter's bare-path form is a unix socket.
		"bare path":             {"Socket /run/x.sock\n" + tables, false, true},
		"include":               {"Include /etc/opendkim.d/x.conf\n", false, false},
		"inet6":                 {"Socket inet6:8891@[::1]\n" + tables, false, false},
		"host name":             {"Socket inet:8891@mail.example\n" + tables, false, false},
		"service name":          {"Socket inet:milter@127.0.0.1\n" + tables, false, false},
		"two sockets":           {"Socket inet:8891@127.0.0.1\nSocket local:/run/x.sock\n" + tables, false, false},
		"one key, no tables":    {"Socket local:/run/x.sock\nKeyFile /etc/dkimkeys/x.private\nDomain example.com\nSelector s\n", false, false},
		"same socket twice":     {"Socket inet:8891@127.0.0.1\nSocket inet:8891@127.0.0.1\n" + tables, true, true},
		"socket with two words": {"Socket inet:8891@127.0.0.1 extra\n" + tables, false, false},
	} {
		serves, judged := ownerOpenDKIMConfServesPostfix([]byte(c.text))
		if serves != c.serves || judged != c.judged {
			t.Errorf("%s: serves %v judged %v, want %v %v", name, serves, judged, c.serves, c.judged)
		}
	}
}

// Arch's record form: pacman names the owning package, its local database
// entry holds the backup list with each file's MD5.
func TestPackageOriginalProvenByPacmansBackupRecord(t *testing.T) {
	arch, ok := opendkimLayoutFor("pacman")
	if !ok {
		t.Fatal("no pacman layout")
	}
	h, layout := installOpenDKIMHost(t, arch)
	h.supported = false // Arch's OpenDKIM has no SenderMacro
	// The content stands in for Arch's file; only its MD5 in the record matters here.
	original := debian13OpenDKIMConf(t)
	if err := os.WriteFile(layout.confPath, original, 0o644); err != nil {
		t.Fatal(err)
	}
	relative := strings.TrimPrefix(layout.confPath, "/")
	files := "%FILES%\netc/\n" + relative + "\nusr/bin/opendkim\n\n%BACKUP%\netc/other.conf\t0123456789abcdef0123456789abcdef\n" + relative + "\t" + md5Hex(original) + "\n\n"
	savedRead := opendkimPackageRecordRead
	t.Cleanup(func() { opendkimPackageRecordRead = savedRead })
	var readPath string
	opendkimPackageRecordRead = func(path string) ([]byte, error) {
		readPath = path
		return []byte(files), nil
	}
	p := &packageRecordHost{opendkimHost: h, answers: map[string]recordAnswer{
		"pacman -Qqo -- " + layout.confPath: {out: "opendkim\n"},
		"pacman -Q -- opendkim":             {out: "opendkim 2.11.0beta2-2\n"},
	}}
	state, _ := reconcileOpenDKIMConf(p.run, layout)
	if state != mailSigningUnsupported || readOrEmpty(layout.confPath) != string(desiredOpenDKIMConf(layout, false)) {
		t.Fatalf("state %s file:\n%s", state, readOrEmpty(layout.confPath))
	}
	if readPath != "/var/lib/pacman/local/opendkim-2.11.0beta2-2/files" || readOrEmpty(layout.confPath+opendkimPackageOriginalSuffix) != string(original) {
		t.Fatalf("record read from %q; copy kept %v", readPath, fileThere(layout.confPath+opendkimPackageOriginalSuffix))
	}
	// The path listed only under %FILES%, or with another hash: not proven.
	for _, record := range []string{
		"%FILES%\n" + relative + "\n\n%BACKUP%\netc/other.conf\t" + md5Hex(original) + "\n",
		"%BACKUP%\n" + relative + "\t0123456789abcdef0123456789abcdef\n",
		"%BACKUP%\n" + relative + "\t" + strings.ToUpper(md5Hex(original)) + "\n",
		// A path and hash under another section is not the backup record.
		"%MTREE%\n" + relative + "\t" + md5Hex(original) + "\n\n%BACKUP%\n",
	} {
		files = record
		if err := os.WriteFile(layout.confPath, original, 0o644); err != nil {
			t.Fatal(err)
		}
		if state, _ := reconcileOpenDKIMConf(p.run, layout); state != mailSigningConfKeptUnsigned || readOrEmpty(layout.confPath) != string(original) {
			t.Fatalf("record %q: state %s, file kept %v", record, state, readOrEmpty(layout.confPath) == string(original))
		}
	}
	for _, answers := range []map[string]recordAnswer{
		{"pacman -Qqo -- " + layout.confPath: {out: "opendkim\nother\n"}, "pacman -Q -- opendkim": {out: "opendkim 2.11.0beta2-2\n"}},
		{"pacman -Qqo -- " + layout.confPath: {out: "opendkim\n", err: errors.New("exit status 1")}, "pacman -Q -- opendkim": {out: "opendkim 2.11.0beta2-2\n"}},
		{"pacman -Qqo -- " + layout.confPath: {out: "opendkim\n"}, "pacman -Q -- opendkim": {out: "opendkim ../../x\n"}},
	} {
		files = "%BACKUP%\n" + relative + "\t" + md5Hex(original) + "\n"
		if _, ok := pacmanBackupRecord((&packageRecordHost{opendkimHost: h, answers: answers}).run, layout.confPath); ok {
			t.Fatalf("proven from %+v", answers)
		}
	}
}

// The parsers of the records, each form that is not a plain match is not known.
func TestPackageRecordParsers(t *testing.T) {
	path := "/etc/opendkim.conf"
	for out, want := range map[string]string{
		"opendkim: /etc/opendkim.conf\n":                        "opendkim",
		"opendkim:amd64: /etc/opendkim.conf\n":                  "opendkim:amd64",
		"opendkim, other: /etc/opendkim.conf\n":                 "",
		"diversion by x from: /etc/opendkim.conf\n":             "",
		"opendkim: /etc/opendkim.conf.d\n":                      "",
		"opendkim: /etc/opendkim.conf\nx: /etc/opendkim.conf\n": "",
		"-x: /etc/opendkim.conf\n":                              "",
		"":                                                      "",
	} {
		if got, ok := dpkgSearchOwner(out, path); got != want || ok != (want != "") {
			t.Errorf("%q: %q %v, want %q", out, got, ok, want)
		}
	}
	if got, ok := pacmanBackupMD5From("%BACKUP%\r\netc/opendkim.conf\t"+debian13OpenDKIMConfMD5+"\r\n", path); !ok || got != debian13OpenDKIMConfMD5 {
		t.Errorf("CRLF record: %q %v", got, ok)
	}
	if isMD5Hex("newconffile") || isMD5Hex(strings.ToUpper(debian13OpenDKIMConfMD5)) || !isMD5Hex(debian13OpenDKIMConfMD5) {
		t.Error("hex check")
	}
}

// What a step that reads without changing anything says about the package's
// own file: not in place, and the next start puts CelikPanel's text there.
func TestObservedPackageOriginalIsNotInPlace(t *testing.T) {
	h, layout := installOpenDKIMHost(t, aptLayout(t))
	original := debian13OpenDKIMConf(t)
	if err := os.WriteFile(layout.confPath, original, 0o644); err != nil {
		t.Fatal(err)
	}
	p := &packageRecordHost{opendkimHost: h, answers: dpkgRecord(layout.confPath, debian13OpenDKIMConfMD5)}
	state, note := observeOpenDKIMConf(p.run, layout)
	if state != mailSigningUnknown || !strings.Contains(note, "unsigned") || !strings.Contains(note, "next panel start") {
		t.Fatalf("state %s note %q", state, note)
	}
	if readOrEmpty(layout.confPath) != string(original) || fileThere(layout.confPath+opendkimPendingSuffix) || h.restarts() != 0 {
		t.Fatal("reading changed something")
	}
}

// A domain's signing setup (ConfigureDKIMSigning) decides the same way as the
// start: the package's original is replaced and handed on to be kept beside
// the file, a pending text goes; an owner's file is kept with the text beside
// it; an absent file is written with nothing kept.
func TestSigningSetupPlansThePackageOriginalLikeTheStart(t *testing.T) {
	h, layout := installOpenDKIMHost(t, aptLayout(t))
	original := debian13OpenDKIMConf(t)
	want := []byte(renderOpenDKIMConf(layout))
	if err := os.WriteFile(layout.confPath+opendkimPendingSuffix, want, 0o644); err != nil {
		t.Fatal(err)
	}
	p := &packageRecordHost{opendkimHost: h, answers: dpkgRecord(layout.confPath, debian13OpenDKIMConfMD5)}
	conf, kept, note := planOpenDKIMConfForSigning(p.run, layout, original, true, want, true)
	if string(conf) != string(want) || string(kept) != string(original) || note != "" || fileThere(layout.confPath+opendkimPendingSuffix) {
		t.Fatalf("package original: conf %v kept %v note %q pending %v", conf != nil, kept != nil, note, fileThere(layout.confPath+opendkimPendingSuffix))
	}
	// Without the record it is kept, with CelikPanel's text beside it.
	conf, kept, note = planOpenDKIMConfForSigning(h.run, layout, original, true, want, true)
	if conf != nil || kept != nil || !strings.Contains(note, "without a DKIM signature") || readOrEmpty(layout.confPath+opendkimPendingSuffix) != string(want) {
		t.Fatalf("not proven: conf %v kept %v note %q", conf != nil, kept != nil, note)
	}
	// An absent file is written; nothing is kept.
	if conf, kept, _ = planOpenDKIMConfForSigning(p.run, layout, nil, false, want, true); string(conf) != string(want) || kept != nil {
		t.Fatalf("absent: conf %v kept %v", conf != nil, kept != nil)
	}
}

// Correction round (16 Dec 2026, review B1): an owner's working OpenDKIM on
// his own socket, with his own Postfix milter list naming that socket, is never
// "mail leaves unsigned"; the judgement is made against the list Postfix
// really uses. The real server's case (the package's file kept while Postfix
// asks CelikPanel's endpoint) is.
func TestOwnersWorkingSetupOnItsOwnSocketIsNotUnsigned(t *testing.T) {
	tables := "KeyTable\t/etc/opendkim/key.table\nSigningTable\trefile:/etc/opendkim/signing.table\n"
	for name, c := range map[string]struct{ socket, list string }{
		// The chroot form Debian's own package file recommends in its comments.
		"chroot unix socket": {"local:/var/spool/postfix/opendkim/opendkim.sock", "unix:opendkim/opendkim.sock"},
		"tutorial port":      {"inet:12301@localhost", "inet:localhost:12301"},
	} {
		t.Run(name, func(t *testing.T) {
			h, layout := installOpenDKIMHost(t, aptLayout(t))
			h.smtpdMilters, h.nonSMTPDMilters = c.list, c.list
			owner := "Socket\t\t" + c.socket + "\n" + tables + "SenderMacro\t\t{auth_authen}\n"
			if err := os.WriteFile(layout.confPath, []byte(owner), 0o644); err != nil {
				t.Fatal(err)
			}
			state, note := reconcileOpenDKIMConf(h.run, layout)
			if state != mailSigningBound || strings.Contains(note, "without a DKIM signature") {
				t.Fatalf("state %s note %q", state, note)
			}
			if observed, note := observeOpenDKIMConf(h.run, layout); observed != mailSigningBound {
				t.Fatalf("observed %s %q", observed, note)
			}
			if readOrEmpty(layout.confPath) != owner || h.restarts() != 0 {
				t.Fatal("the owner's file was changed or OpenDKIM restarted")
			}
			// Without the login line it keeps the earlier words, never "unsigned".
			if err := os.WriteFile(layout.confPath, []byte("Socket\t\t"+c.socket+"\n"+tables), 0o644); err != nil {
				t.Fatal(err)
			}
			if state, note := reconcileOpenDKIMConf(h.run, layout); state != mailSigningConfKept {
				t.Fatalf("without the line: %s %q", state, note)
			}
		})
	}
	h, layout := installOpenDKIMHost(t, aptLayout(t))
	original := debian13OpenDKIMConf(t)
	if err := os.WriteFile(layout.confPath, original, 0o644); err != nil {
		t.Fatal(err)
	}
	// The package's file not proven (no record), Postfix asks CelikPanel's endpoint.
	state, note := reconcileOpenDKIMConf(h.run, layout)
	if state != mailSigningConfKeptUnsigned || !strings.Contains(note, "Postfix hands mail to OpenDKIM at "+opendkimSocket) {
		t.Fatalf("the real server's case: %s %q", state, note)
	}
	// The same with another spelling of the endpoint in the list Postfix uses.
	h.smtpdMilters = "inet:localhost:8891"
	if observed, _ := observeOpenDKIMConf(h.run, layout); observed != mailSigningConfKeptUnsigned {
		t.Fatalf("localhost spelling: %s", observed)
	}
	// Lists that cannot be read, or a submission list without the endpoint:
	// not judged, the earlier conf_kept path.
	for _, setup := range []func(){
		func() { h.milterUnread = true },
		func() {
			h.milterUnread, h.smtpdMilters, h.nonSMTPDMilters = false, "unix:opendkim/opendkim.sock", opendkimMilter
		},
		func() { h.smtpdMilters = "$dkim_milters" },
	} {
		setup()
		if state, note := reconcileOpenDKIMConf(h.run, layout); state != mailSigningConfKept {
			t.Fatalf("not judged: %s %q (smtpd %q, unread %v)", state, note, h.smtpdMilters, h.milterUnread)
		}
		if observed, _ := observeOpenDKIMConf(h.run, layout); observed != mailSigningConfKept {
			t.Fatalf("observed, not judged: %s (smtpd %q)", observed, h.smtpdMilters)
		}
	}
}

// Correction round (16 Dec 2026, review S1): the package's original is
// replaced only while both of Postfix's milter lists are CelikPanel's own (an
// empty one counts) or name its OpenDKIM endpoint. Where the owner's list
// points elsewhere, or cannot be read, the file is kept as before and the note
// says it is the package's own file, not one the owner changed.
func TestPackageOriginalIsKeptWhenTheOwnersMilterListPointsElsewhere(t *testing.T) {
	original := debian13OpenDKIMConf(t)
	for name, c := range map[string]struct {
		smtpd, nonSMTPD string
		unread          bool
		want            string // the state; bound means replaced
	}{
		"owner's unix socket":            {"unix:opendkim/opendkim.sock", "unix:opendkim/opendkim.sock", false, mailSigningConfKept},
		"lists cannot be read":           {"", "", true, mailSigningConfKept},
		"owner's list for local mail":    {opendkimMilter, "unix:opendkim/opendkim.sock", false, mailSigningConfKeptUnsigned},
		"new server, empty lists":        {"", "", false, mailSigningBound},
		"CelikPanel's lists":             {opendkimMilter + ", " + rspamdMilter, opendkimMilter, false, mailSigningBound},
		"owner's filter beside OpenDKIM": {"inet:127.0.0.1:8891, inet:127.0.0.1:9999", "inet:localhost:8891", false, mailSigningBound},
	} {
		t.Run(name, func(t *testing.T) {
			h, layout := installOpenDKIMHost(t, aptLayout(t))
			h.smtpdMilters, h.nonSMTPDMilters, h.milterUnread = c.smtpd, c.nonSMTPD, c.unread
			if err := os.WriteFile(layout.confPath, original, 0o644); err != nil {
				t.Fatal(err)
			}
			p := &packageRecordHost{opendkimHost: h, answers: dpkgRecord(layout.confPath, debian13OpenDKIMConfMD5)}
			want := []byte(renderOpenDKIMConf(layout))
			conf, kept, planNote := planOpenDKIMConfForSigning(p.run, layout, original, true, want, true)
			state, note := reconcileOpenDKIMConf(p.run, layout)
			if state != c.want {
				t.Fatalf("state %s, want %s; note %q", state, c.want, note)
			}
			if c.want == mailSigningBound {
				if readOrEmpty(layout.confPath) != string(want) || readOrEmpty(layout.confPath+opendkimPackageOriginalSuffix) != string(original) ||
					string(conf) != string(want) || string(kept) != string(original) {
					t.Fatal("the package's file was not replaced, or not by the signing setup's plan")
				}
				return
			}
			if readOrEmpty(layout.confPath) != string(original) || h.restarts() != 0 || fileThere(layout.confPath+opendkimPackageOriginalSuffix) || conf != nil || kept != nil {
				t.Fatalf("the package's file was not kept (restarts %d, plan %v)", h.restarts(), conf != nil)
			}
			for _, said := range []string{note, planNote} {
				if strings.Contains(said, "changed by") {
					t.Fatalf("the note says the owner changed the package's file: %q", said)
				}
				if state == mailSigningConfKept && (!strings.Contains(said, "opendkim package's own file") || !strings.Contains(said, "postconf -X smtpd_milters non_smtpd_milters")) {
					t.Fatalf("the note does not say what the file is and what the owner does: %q", said)
				}
			}
			if observed, observedNote := observeOpenDKIMConf(p.run, layout); observed != c.want || strings.Contains(observedNote, "changed by") {
				t.Fatalf("observed %s %q", observed, observedNote)
			}
		})
	}
}

// Correction round (16 Dec 2026, review S3): when the copy of the package's
// file cannot be written, nothing changes, on the start's path and on the
// signing setup's: the file is as it was, no candidate is left, no restart is
// owed or made.
func TestPackageOriginalIsNotReplacedWhenItsCopyCannotBeWritten(t *testing.T) {
	h, layout := installOpenDKIMHost(t, aptLayout(t))
	original := debian13OpenDKIMConf(t)
	if err := os.WriteFile(layout.confPath, original, 0o644); err != nil {
		t.Fatal(err)
	}
	copyPath := layout.confPath + opendkimPackageOriginalSuffix
	opendkimConfWrite = func(path string, data []byte, mode os.FileMode) error {
		if path == copyPath {
			return errors.New("read-only file system")
		}
		return os.WriteFile(path, data, mode)
	}
	unchanged := func(step string) {
		t.Helper()
		if readOrEmpty(layout.confPath) != string(original) || fileThere(layout.confPath+opendkimCandidateSuffix) || fileThere(copyPath) ||
			openDKIMRestartIsOwed() || h.restarts() != 0 {
			t.Fatalf("%s changed something: candidate %v copy %v owed %v restarts %d", step,
				fileThere(layout.confPath+opendkimCandidateSuffix), fileThere(copyPath), openDKIMRestartIsOwed(), h.restarts())
		}
	}
	p := &packageRecordHost{opendkimHost: h, answers: dpkgRecord(layout.confPath, debian13OpenDKIMConfMD5)}
	state, note := reconcileOpenDKIMConf(p.run, layout)
	if state != mailSigningFailed || !strings.Contains(note, "could not keep") || !strings.Contains(note, "was not changed") {
		t.Fatalf("start: %s %q", state, note)
	}
	unchanged("the start")
	held, err := installCheckedOpenDKIMConf(p.run, layout.confPath, []byte(renderOpenDKIMConf(layout)), original)
	if err == nil || held || !strings.Contains(err.Error(), "could not keep") {
		t.Fatalf("signing setup: held %v err %v", held, err)
	}
	unchanged("the signing setup")
}
