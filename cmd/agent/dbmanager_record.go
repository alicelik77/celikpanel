package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// The database tool's seal and probe record and the writing of its four unit
// files (docs/DBMANAGER-JOIN-DESIGN.md §D.6, §D.3; slice S1, part 2).
//
// Whose file it is: a file whose whole SHA-256 matches one of the sealed
// entries for its path is CelikPanel's own, whichever release wrote it, and
// is rewritten with this release's render. A file that matches none is the
// owner's (D-022, D-031): it is kept and named, never written over. The seal
// check runs BEFORE services.ApplyManagedSiteFile, because that function
// takes any file whose render header matches its own body for CelikPanel's
// unchanged text, whoever wrote it.
//
// Mühür kuralı: dosyanın tamamının SHA-256'sı o yol için mühürlenmiş bir
// kayda uyuyorsa dosya CelikPanel'indir ve yeniden yazılır; hiçbirine
// uymuyorsa sahibinindir, korunur ve adı verilir.

// dbManagerRecordPath is the record, beside the sandbox ledger.
var dbManagerRecordPath = filepath.Join(hostingpath.ServiceMutationStateRoot(), "sandbox", "dbmanager.json")

// dbManagerRecordMu is the one lock of the record file.
var dbManagerRecordMu sync.Mutex

// errDBManagerRecordUnreadable: the record exists but cannot be read; it is
// never written over.
var errDBManagerRecordUnreadable = errors.New("the database tool's record could not be read")

// loadDBManagerRecord reads the record: no file is an empty record; a file
// that cannot be read, is not the record's JSON or has no format is an
// error, so nothing is written on that reading.
func loadDBManagerRecord(path string) (sitesandbox.DBManagerRecord, error) {
	record := sitesandbox.DBManagerRecord{Format: sitesandbox.DBManagerRecordFormat}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return record, nil
	}
	if err == nil {
		record = sitesandbox.DBManagerRecord{}
		err = json.Unmarshal(raw, &record)
	}
	if err == nil && record.Format < 1 {
		err = errors.New("no format")
	}
	if err != nil {
		return sitesandbox.DBManagerRecord{}, fmt.Errorf("%w (%s): %v; nothing was written. The server owner checks or removes that file", errDBManagerRecordUnreadable, path, err)
	}
	return record, nil
}

// updateDBManagerRecord changes the record under its lock; change reports
// whether it changed anything. A record that cannot be read is never
// written over. A record written by a newer release keeps its format number
// and every field this release does not know (sitesandbox.DBManagerRecord
// writes them back), so its body is never thinned.
func updateDBManagerRecord(path string, change func(*sitesandbox.DBManagerRecord) bool) (sitesandbox.DBManagerRecord, error) {
	dbManagerRecordMu.Lock()
	defer dbManagerRecordMu.Unlock()
	record, err := loadDBManagerRecord(path)
	if err != nil {
		return record, err
	}
	if !change(&record) {
		return record, nil
	}
	raw, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return record, err
	}
	return record, writePrivateFile(path, raw)
}

// dbManagerFile is one of the four files with this release's text.
type dbManagerFile struct {
	Path string
	Body string
}

// sealedText is the file's whole text as written (render header and body).
func (f dbManagerFile) sealedText() string {
	return services.SealManagedTextWith(services.ManagedHeaderPrefixHash, f.Body)
}

func sha256HexOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// dbManagerFileState is what the seal rule says of a file on disk.
type dbManagerFileState struct {
	Path string `json:"path"`
	// State: "absent", "ours" (it matches a sealed entry, or is byte for
	// byte the text this build renders now: the one rule State and the
	// write path share), "owner" (it matches none) or "unreadable".
	State  string `json:"state"`
	SHA256 string `json:"sha256,omitempty"`
	// Outcome of a write: "written", "unchanged", "missing", "kept",
	// "refused".
	Outcome string `json:"outcome,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// inspectDBManagerFile applies the seal rule to one file, read only: it never
// follows a link.
func inspectDBManagerFile(record sitesandbox.DBManagerRecord, f dbManagerFile) dbManagerFileState {
	st := dbManagerFileState{Path: f.Path}
	info, err := os.Lstat(f.Path)
	if errors.Is(err, os.ErrNotExist) {
		st.State = "absent"
		return st
	}
	if err != nil || !info.Mode().IsRegular() {
		st.State, st.Detail = "unreadable", "not a regular file"
		return st
	}
	raw, err := os.ReadFile(f.Path)
	if err != nil {
		st.State, st.Detail = "unreadable", err.Error()
		return st
	}
	st.SHA256 = sha256HexOf(raw)
	switch {
	case record.Sealed(f.Path, st.SHA256), f.Body != "" && st.SHA256 == sha256HexOf([]byte(f.sealedText())):
		st.State = "ours"
	default:
		st.State = "owner"
	}
	return st
}

// dbManagerOwed is what writing files owes afterwards: a reload, and the
// stops a changed template needs (§D.10).
func dbManagerOwed(path string) sitesandbox.DBManagerPending {
	switch filepath.Base(path) {
	case sitesandbox.DBManagerServiceTemplate:
		return sitesandbox.DBManagerPending{Reload: true, StopInstances: true}
	case sitesandbox.DBManagerSocketTemplate("http", ""), sitesandbox.DBManagerSocketTemplate("control", ""):
		return sitesandbox.DBManagerPending{Reload: true, StopSockets: true}
	}
	return sitesandbox.DBManagerPending{Reload: true}
}

// applyDBManagerFiles writes the files the seal rule allows. create: an
// absent file is written (Install); otherwise it stays "missing" (a file the
// owner deleted is offered back, never recreated by itself, §D.7). The seals
// of this release's texts and the work the writes will owe (the reload and
// the stops, DBManagerPending) are recorded BEFORE any file is written, so a
// crash between the two never leaves CelikPanel's own text looking like the
// owner's, and never loses the reload or the stops (fix round 1, B3): the
// caller does them from the record and clears the mark only then. A crash
// after the seals and before every file is written reads as partly
// installed (every file present and sealed is "installed", §D.7). After the
// writes each path keeps only the seal of the text now on disk (fix round 1,
// B7). Seals of paths this release does not manage are kept: a newer release
// may manage a file this one does not know, and after a return it must still
// find its seal (fix round 2, minor 4).
func applyDBManagerFiles(recordPath string, files []dbManagerFile, release, at string, create bool) ([]dbManagerFileState, error) {
	record, err := loadDBManagerRecord(recordPath)
	if err != nil {
		return nil, err
	}
	states := make([]dbManagerFileState, len(files))
	var owed sitesandbox.DBManagerPending
	for i, f := range files {
		states[i] = inspectDBManagerFile(record, f)
		text := sha256HexOf([]byte(f.sealedText()))
		if states[i].State == "ours" && states[i].SHA256 != text || states[i].State == "absent" && create {
			o := dbManagerOwed(f.Path)
			owed.Reload = true
			owed.StopSockets = owed.StopSockets || o.StopSockets
			owed.StopInstances = owed.StopInstances || o.StopInstances
		}
	}
	if _, err := updateDBManagerRecord(recordPath, func(r *sitesandbox.DBManagerRecord) bool {
		changed := false
		for i, f := range files {
			if states[i].State == "ours" || (states[i].State == "absent" && create) {
				changed = r.AddSeal(f.Path, sha256HexOf([]byte(f.sealedText())), release, at) || changed
			}
		}
		if owed.Any() {
			changed = r.Owe(owed, at) || changed
		}
		return changed
	}); err != nil {
		return nil, err
	}
	trigger := ""
	if create {
		trigger = transport.SiteFileTriggerCreate
	}
	for i, f := range files {
		switch states[i].State {
		case "owner":
			states[i].Outcome = "kept"
			continue
		case "unreadable":
			states[i].Outcome = "refused"
			continue
		}
		result, err := services.ApplyManagedSiteFile(services.ManagedSiteFile{
			Kind: "dbmanager_unit", Path: f.Path, HeaderPrefix: services.ManagedHeaderPrefixHash,
			Body: f.Body, Trigger: trigger, IncludeDir: f.Path + ".d",
		}, nil, nil)
		if err != nil {
			return states, fmt.Errorf("%s: %v", f.Path, err)
		}
		switch result.Outcome {
		case transport.SiteFileOutcomeWritten, transport.SiteFileOutcomeRecreated:
			states[i].Outcome = "written"
		case transport.SiteFileOutcomeUnchanged:
			states[i].Outcome = "unchanged"
		case transport.SiteFileOutcomeMissing:
			states[i].Outcome = "missing"
		case transport.SiteFileOutcomeKept:
			states[i].Outcome = "kept"
		default:
			states[i].Outcome, states[i].Detail = "refused", result.Reason+" "+result.Detail
		}
	}
	_, err = updateDBManagerRecord(recordPath, func(r *sitesandbox.DBManagerRecord) bool {
		changed := false
		for i, f := range files {
			if states[i].Outcome == "written" || states[i].Outcome == "unchanged" {
				changed = r.KeepSeal(f.Path, sha256HexOf([]byte(f.sealedText()))) || changed
			}
		}
		return changed
	})
	return states, err
}

// removeDBManagerFiles removes the files that are CelikPanel's own and
// forgets the seals of every managed path, also of a file the owner changed,
// which is kept and reported as left with the owner: after a Remove the tool
// reads as not installed (fix round 1, B6). Seals of paths this release does
// not manage are kept (fix round 2, minor 4). The reload it owes is recorded
// before the first file is removed. On a server where the tool never was
// (no seal, no owed work) it writes nothing: wrote is false (fix round 1).
func removeDBManagerFiles(recordPath string, files []dbManagerFile) (states []dbManagerFileState, wrote bool, err error) {
	record, err := loadDBManagerRecord(recordPath)
	if err != nil {
		return nil, false, err
	}
	states = make([]dbManagerFileState, len(files))
	for i, f := range files {
		states[i] = inspectDBManagerFile(record, f)
	}
	if !record.HasAnySeal() && !record.Pending.Any() {
		for i := range states {
			if states[i].State == "absent" {
				states[i].Outcome = "absent"
			} else {
				states[i].Outcome = "kept"
			}
		}
		return states, false, nil
	}
	at := time.Now().UTC().Format(time.RFC3339)
	if _, err := updateDBManagerRecord(recordPath, func(r *sitesandbox.DBManagerRecord) bool {
		return r.Owe(sitesandbox.DBManagerPending{Reload: true}, at)
	}); err != nil {
		return states, true, err
	}
	for i, f := range files {
		switch states[i].State {
		case "ours":
			if err := os.Remove(f.Path); err != nil && !errors.Is(err, os.ErrNotExist) {
				return states, true, fmt.Errorf("remove %s: %v", f.Path, err)
			}
			_ = os.Remove(f.Path + ".celikpanel-pending")
			states[i].Outcome = "removed"
		case "absent":
			states[i].Outcome = "absent"
		default:
			states[i].Outcome = "kept"
		}
	}
	_, err = updateDBManagerRecord(recordPath, func(r *sitesandbox.DBManagerRecord) bool {
		changed := false
		for _, f := range files {
			if r.HasSeals(f.Path) {
				r.DropSeals(f.Path)
				changed = true
			}
		}
		return changed
	})
	return states, true, err
}
