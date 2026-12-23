package support

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The store: one folder per report under DATA_DIR/reports/. A new report is written into a temporary
// folder, synced, renamed and the parent synced before anybody is told that it was received; a change
// replaces report.json the same way. Files are 0600, folders 0700. A folder that cannot be read is left
// where it is, named on the desk, and hides no other. Memory holds an index without the long texts.
//
//	reports/R-2026-0001/report.json   one report
//	reports/R-2026-0001/<random>.png  its pictures, redrawn (pictures.go)
//	form.key                          the key that signs tickets and picture addresses, made once
//	numbers.json                      the last number given in each year: none is given twice
//	notice.json                       when the suspicious reports were last looked at and mailed about, and the wrong passwords of a day

const (
	stateReceived  = "received"
	stateLooking   = "looking"
	stateAccepted  = "accepted"
	stateFixed     = "fixed"
	stateNotDefect = "not-defect"

	stateAnswered   = "answered"
	stateNoted      = "noted"
	statePlanned    = "planned"
	stateDone       = "done"
	stateNotPlanned = "not-planned"

	kindProblem    = "problem"
	kindQuestion   = "question"
	kindSuggestion = "suggestion"

	mailNone    = "none"
	mailWaiting = "waiting" // to be sent at NextTry
	mailSent    = "sent"
	mailFailed  = "failed" // given up after seven days
)

var kinds = []string{kindProblem, kindQuestion, kindSuggestion}

// Every message begins with one of the general states; how it ends depends on its kind: a question is
// never "not a fault".
var (
	generalStates = []string{stateReceived, stateLooking}
	kindStates    = map[string][]string{
		kindProblem:    {stateAccepted, stateFixed, stateNotDefect},
		kindQuestion:   {stateAnswered},
		kindSuggestion: {stateNoted, statePlanned, stateDone, stateNotPlanned},
	}
)

func stateOfKind(state, kind string) bool {
	return known(kinds, kind) && (known(generalStates, state) || known(kindStates[kind], state))
}

func anyState(state string) bool {
	return known(generalStates, state) || slices.ContainsFunc(kinds, func(k string) bool { return known(kindStates[k], state) })
}

func closedState(s string) bool {
	return known([]string{stateFixed, stateNotDefect, stateAnswered, stateDone, stateNotPlanned}, s)
}

// namesVersion: the state says "in version N".
func namesVersion(s string) bool { return s == stateFixed || s == stateDone }

type mailState struct {
	State     string    `json:"state"`
	Attempts  int       `json:"attempts,omitempty"`
	FirstTry  time.Time `json:"first_try,omitzero"`
	LastTry   time.Time `json:"last_try,omitzero"`
	NextTry   time.Time `json:"next_try,omitzero"`
	SentAt    time.Time `json:"sent_at,omitzero"`
	LastError string    `json:"last_error,omitempty"` // the step only (connect, tls, sign_in, ...)
}

// replyMail is the last answer sent by e-mail: the text as it was when the button was pressed, and when
// it was pressed in the last day (for the daily limit).
type replyMail struct {
	mailState
	Text  string      `json:"text,omitempty"`
	Asked []time.Time `json:"asked,omitempty"`
}

// form is what the visitor typed.
type form struct {
	Kind    string `json:"kind"`
	Lang    string `json:"lang"`
	What    string `json:"what"`
	Before  string `json:"before,omitempty"`
	Screen  string `json:"screen,omitempty"`
	Version string `json:"version,omitempty"`
	System  string `json:"system"`
	Page    string `json:"page,omitempty"`
	Email   string `json:"email,omitempty"`
}

type picture struct {
	File   string `json:"file"`
	Type   string `json:"type"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type message struct {
	At   time.Time `json:"at"`
	Text string    `json:"text"`
}

type report struct {
	V        int       `json:"v"`
	Number   string    `json:"number"`
	Received time.Time `json:"received"`
	form
	Pictures []picture `json:"pictures,omitempty"`
	Key      string    `json:"key"`              // SHA-256 of the status key; the key itself is nowhere
	Ticket   string    `json:"ticket,omitempty"` // SHA-256 of the used ticket's nonce
	Print    string    `json:"print,omitempty"`  // SHA-256 of the form that came with it: the same one again is no second report
	Held     bool      `json:"held,omitempty"`
	Signs    []string  `json:"signs,omitempty"`
	Messages []message `json:"messages,omitempty"`

	Unread   bool      `json:"unread,omitempty"`
	State    string    `json:"state"`
	ClosedAt time.Time `json:"closed_at,omitzero"`
	SameAs   string    `json:"same_as,omitempty"` // kind, state, case and version follow that report
	Case     string    `json:"case,omitempty"`
	FixedIn  string    `json:"fixed_in,omitempty"`
	Reply    string    `json:"reply,omitempty"`
	ReplyAt  time.Time `json:"reply_at,omitzero"`
	Note     string    `json:"note,omitempty"` // never leaves the desk

	Mail      mailState `json:"mail"`
	ReplyMail replyMail `json:"reply_mail"`
}

// entry is the index's view of a report: the first words only, no other long text.
type entry struct {
	report
	first   string
	text    [32]byte
	size    int64
	unsaved bool // the mail states are newer than the file (remember)
}

var (
	errNotReady = errors.New("the data folder cannot be used")
	errNotFound = errors.New("no such report")
	errDamaged  = errors.New("the report cannot be read")
	errNoRoom   = errors.New("the data limit is reached")

	numberPattern = regexp.MustCompile(`^R-(20\d{2})-(\d{4,7})$`)
	picturePlace  = regexp.MustCompile(`^[A-Za-z0-9_-]{22}\.(?:png|jpg)$`)
)

const (
	reportFile    = "report.json"
	maxRecordFile = 1 << 20
)

type notice struct {
	Seen time.Time `json:"seen,omitzero"` // the suspicious reports were last looked at
	Sent time.Time `json:"sent,omitzero"` // the last notice about them

	Tries []time.Time `json:"tries,omitempty"` // wrong passwords for the desk in the last day, from everybody
}

type store struct {
	dir       string
	now       func() time.Time
	limit     int64
	heldLimit int64

	mu      sync.Mutex
	ok      bool
	key     []byte
	index   map[string]*entry
	byKey   map[string]string // hash of the status key -> number
	damaged map[string]bool
	last    map[string]int // year -> the last number given
	notice  notice
	other   int64 // bytes of damaged reports

	beforeRename func() error // tests: fail a write
}

func newStore(dir string, limit, heldLimit int64, now func() time.Time) *store {
	st := &store{dir: dir, now: now, limit: limit, heldLimit: heldLimit}
	st.reset()
	st.key = make([]byte, 32) // until the folder can be used: tickets work, reports are not received
	_, _ = rand.Read(st.key)
	return st
}

func (st *store) reset() {
	st.index, st.byKey, st.damaged = map[string]*entry{}, map[string]string{}, map[string]bool{}
	st.last, st.notice, st.other = map[string]int{}, notice{}, 0
}

func (st *store) reports() string             { return filepath.Join(st.dir, "reports") }
func (st *store) folder(number string) string { return filepath.Join(st.reports(), number) }

func (st *store) ready() bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.ok
}

func (st *store) secret() []byte {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.key
}

func hashOf(s string) [32]byte { return sha256.Sum256([]byte(s)) }

func hexHash(s string) string {
	sum := hashOf(s)
	return hex.EncodeToString(sum[:])
}

func randomName() string {
	raw := make([]byte, 16)
	_, _ = rand.Read(raw) // never fails (crypto/rand)
	return b64.EncodeToString(raw)
}

// open makes the folders, reads the key and every report. It may be called again after a failure.
func (st *store) open() error {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.ok {
		return nil
	}
	for _, dir := range []string{st.dir, st.reports()} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		// Only when it is needed: a program that shuts itself off may no longer change a mode.
		if info, err := os.Stat(dir); err != nil {
			return err
		} else if info.Mode().Perm() != 0o700 {
			if err := os.Chmod(dir, 0o700); err != nil {
				return err
			}
		}
	}
	st.reset()
	if err := st.loadKey(); err != nil {
		return err
	}
	files, err := os.ReadDir(st.dir)
	if err != nil {
		return err
	}
	for _, f := range files { // writes the program did not finish
		if strings.HasPrefix(f.Name(), ".tmp-") && f.Type().IsRegular() {
			_ = os.Remove(filepath.Join(st.dir, f.Name()))
		}
	}
	numbersDamaged := false
	if data, err := readSmall(filepath.Join(st.dir, "numbers.json")); err == nil {
		if json.Unmarshal(data, &st.last) != nil || st.last == nil {
			st.last, numbersDamaged = map[string]int{}, true
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		numbersDamaged = true
	}
	if data, err := readSmall(filepath.Join(st.dir, "notice.json")); err == nil {
		_ = json.Unmarshal(data, &st.notice) // helps, but nothing is lost without it
	}
	folders, err := os.ReadDir(st.reports())
	if err != nil {
		return err
	}
	for _, f := range folders {
		name := f.Name()
		if strings.HasPrefix(name, ".tmp-") { // a report not received, or one being deleted
			_ = os.RemoveAll(filepath.Join(st.reports(), name))
			continue
		}
		m := numberPattern.FindStringSubmatch(name)
		if m == nil || !f.IsDir() {
			continue // not ours
		}
		if n, _ := strconv.Atoi(m[2]); n > st.last[m[1]] {
			st.last[m[1]] = n
		}
		st.sweepFolder(name)
		rec, err := st.read(name)
		if err != nil {
			st.damaged[name] = true
			st.other += folderSize(st.folder(name))
			continue
		}
		st.keep(rec)
	}
	if numbersDamaged { // deleted reports may have had higher numbers: leave a gap
		st.last[strconv.Itoa(st.now().UTC().Year())] += 1000
	}
	// The folder can be read; can it be written?
	if err := st.write(filepath.Join(st.dir, "write-test"), []byte("ok\n")); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(st.dir, "write-test")); err != nil {
		return err
	}
	st.ok = true
	return nil
}

func (st *store) sweepFolder(number string) {
	files, _ := os.ReadDir(st.folder(number))
	for _, f := range files {
		if strings.HasPrefix(f.Name(), ".tmp-") {
			_ = os.Remove(filepath.Join(st.folder(number), f.Name()))
		}
	}
}

func (st *store) loadKey() error {
	name := filepath.Join(st.dir, "form.key")
	data, err := readSmall(name)
	if err == nil {
		if key, err := b64.DecodeString(strings.TrimSpace(string(data))); err == nil && len(key) == 32 {
			st.key = key
			return nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// None yet, or a damaged one: a new key only means that open pages fetch a new ticket.
	key := make([]byte, 32)
	_, _ = rand.Read(key)
	if err := st.write(name, []byte(b64.EncodeToString(key)+"\n")); err != nil {
		return err
	}
	st.key = key
	return nil
}

func readSmall(name string) ([]byte, error) { return readRegular(name, maxRecordFile) }

func readRegular(name string, limit int64) ([]byte, error) {
	info, err := os.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, errDamaged
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, limit))
}

// write puts data under name so that after a power cut the name holds either the old content or the new.
func (st *store) write(name string, data []byte) error {
	tmp := filepath.Join(filepath.Dir(name), ".tmp-"+randomName())
	err := writeSynced(tmp, data)
	if err == nil && st.beforeRename != nil {
		err = st.beforeRename()
	}
	if err == nil {
		err = os.Rename(tmp, name)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return syncDir(filepath.Dir(name))
}

func writeSynced(name string, data []byte) error {
	f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

func syncDir(dir string) error {
	if runtime.GOOS == "windows" { // only for a trial on a desk computer: Windows syncs no folder
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}

// onDisk is what a file of n bytes takes: whole blocks, and one for its names.
func onDisk(n int) int64 { return (int64(n)+4095)/4096*4096 + 4096 }

func folderSize(dir string) (size int64) {
	files, _ := os.ReadDir(dir)
	for _, f := range files {
		if info, err := f.Info(); err == nil {
			size += onDisk(int(info.Size()))
		}
	}
	return size
}

func (st *store) read(number string) (*report, error) {
	if !numberPattern.MatchString(number) {
		return nil, errDamaged
	}
	data, err := readSmall(filepath.Join(st.folder(number), reportFile))
	if err != nil {
		if _, serr := os.Lstat(st.folder(number)); errors.Is(serr, os.ErrNotExist) {
			return nil, errNotFound
		}
		return nil, errDamaged
	}
	var rec report
	if json.Unmarshal(data, &rec) != nil || rec.V != 1 || rec.Number != number || rec.Received.IsZero() || len(rec.Key) != 64 ||
		!stateOfKind(rec.State, rec.Kind) || len(rec.Pictures) > maxPictures {
		return nil, errDamaged
	}
	for _, p := range rec.Pictures {
		if !picturePlace.MatchString(p.File) || p.Type != typePNG && p.Type != typeJPEG {
			return nil, errDamaged
		}
	}
	return &rec, nil
}

func known(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func encodeReport(rec *report) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	err := enc.Encode(rec)
	return buf.Bytes(), err
}

// keep puts a report that is on the disk into the index.
func (st *store) keep(rec *report) {
	e := &entry{report: *rec, first: firstWords(rec.What, 110), text: textPrint(rec.form), size: folderSize(st.folder(rec.Number))}
	e.What, e.Before, e.Screen, e.Reply, e.Note, e.Messages, e.ReplyMail.Text = "", "", "", "", "", nil, ""
	st.index[rec.Number] = e
	st.byKey[rec.Key] = rec.Number
}

func (st *store) usedLocked() (all, held int64) {
	all = st.other
	for _, e := range st.index {
		all += e.size
		if e.Held {
			held += e.size
		}
	}
	return all, held
}

// used is what all reports take, and what the suspicious ones take of it.
func (st *store) used() (all, held int64) {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.usedLocked()
}

// fits says whether size more bytes stay within the data limit. The last tenth is for reports without
// pictures, so that pictures alone cannot close the form; suspicious reports have a share of their own.
func (st *store) fits(size int64, pictures, held bool) bool {
	all, waiting := st.usedLocked()
	limit := st.limit
	if pictures {
		limit -= limit / 10
	}
	return all+size <= limit && (!held || waiting+size <= st.heldLimit)
}

// add gives the report its number and stores it with its pictures. When it returns nil all of it is on
// the disk.
func (st *store) add(rec *report, pictures []cleanPicture) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.ok {
		return errNotReady
	}
	rec.V, rec.Pictures = 1, nil
	size := int64(0)
	for _, p := range pictures {
		rec.Pictures = append(rec.Pictures, picture{File: randomName() + p.extension(), Type: p.Type, Width: p.Width, Height: p.Height})
		size += onDisk(len(p.Data))
	}
	rec.Number = "R-2000-0000"
	data, err := encodeReport(rec)
	if err != nil {
		return err
	}
	if !st.fits(size+onDisk(len(data)), len(pictures) > 0, rec.Held) {
		return errNoRoom
	}

	// The number first: a crash after this skips one, and none is ever given twice.
	year := strconv.Itoa(rec.Received.UTC().Year())
	n := st.last[year] + 1
	last := map[string]int{year: n}
	for y, v := range st.last {
		if y != year {
			last[y] = v
		}
	}
	numbers, err := json.Marshal(last)
	if err != nil {
		return err
	}
	if err := st.write(filepath.Join(st.dir, "numbers.json"), append(numbers, '\n')); err != nil {
		return err
	}
	st.last = last
	rec.Number = "R-" + year + "-" + strings.Repeat("0", max(0, 4-len(strconv.Itoa(n)))) + strconv.Itoa(n)
	if data, err = encodeReport(rec); err != nil {
		return err
	}

	tmp := filepath.Join(st.reports(), ".tmp-"+randomName())
	err = os.Mkdir(tmp, 0o700)
	for i := 0; err == nil && i < len(pictures); i++ {
		err = writeSynced(filepath.Join(tmp, rec.Pictures[i].File), pictures[i].Data)
	}
	if err == nil {
		err = writeSynced(filepath.Join(tmp, reportFile), data)
	}
	if err == nil {
		err = syncDir(tmp)
	}
	if err == nil && st.beforeRename != nil {
		err = st.beforeRename()
	}
	if err == nil {
		err = os.Rename(tmp, st.folder(rec.Number))
	}
	if err == nil {
		if err = syncDir(st.reports()); err != nil { // the visitor is told "not received": leave nothing behind
			_ = os.RemoveAll(st.folder(rec.Number))
		}
	}
	if err != nil {
		_ = os.RemoveAll(tmp)
		return err
	}
	st.keep(rec)
	return nil
}

// full reads one report with its long texts.
func (st *store) full(number string) (*report, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.fullLocked(number)
}

func (st *store) fullLocked(number string) (*report, error) {
	if !st.ok {
		return nil, errNotReady
	}
	e, ok := st.index[number]
	if !ok {
		return nil, errNotFound
	}
	rec, err := st.read(number)
	if err != nil { // removed by hand, or damaged
		st.forget(number)
		if !errors.Is(err, errNotFound) {
			st.damaged[number] = true
			st.other += folderSize(st.folder(number))
		}
		return nil, err
	}
	if e.unsaved {
		text := rec.ReplyMail.Text
		rec.Mail, rec.ReplyMail = e.Mail, e.ReplyMail
		rec.ReplyMail.Text = text
	}
	return rec, nil
}

func (st *store) forget(number string) {
	if e := st.index[number]; e != nil {
		delete(st.byKey, e.Key)
		delete(st.index, number)
	}
}

// byStatusKey finds the report whose status key this is.
func (st *store) byStatusKey(key string) (*report, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.ok {
		return nil, errNotReady
	}
	number, ok := st.byKey[hexHash(key)]
	if !ok {
		return nil, errNotFound
	}
	return st.fullLocked(number)
}

// update changes one report. change returns an error to leave it as it is.
func (st *store) update(number string, change func(*report) error) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.updateLocked(number, change)
}

func (st *store) updateLocked(number string, change func(*report) error) error {
	rec, err := st.fullLocked(number)
	if err != nil {
		return err
	}
	if err := change(rec); err != nil {
		return err
	}
	return st.put(rec)
}

func (st *store) put(rec *report) error {
	data, err := encodeReport(rec)
	if err != nil {
		return err
	}
	if len(data) > maxRecordFile {
		return errNoRoom
	}
	if err := st.write(filepath.Join(st.folder(rec.Number), reportFile), data); err != nil {
		return err
	}
	st.keep(rec)
	return nil
}

// root is the report that number is the same as, or number itself.
func (st *store) root(number string) string {
	for range 100 {
		e := st.index[number]
		if e == nil || e.SameAs == "" || st.index[e.SameAs] == nil {
			return number
		}
		number = e.SameAs
	}
	return number
}

// addMessage adds what a reporter wrote later, within the data limit.
func (st *store) addMessage(number string, change func(*report) error, size int64) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	e := st.index[number]
	if e == nil {
		return errNotFound
	}
	if !st.fits(size, false, e.Held) {
		return errNoRoom
	}
	return st.updateLocked(number, change)
}

// due lists the reports with a mail to send now, and the time of the next one after them.
func (st *store) due(now time.Time) (numbers []string, next time.Time) {
	st.mu.Lock()
	defer st.mu.Unlock()
	for number, e := range st.index {
		ready := false
		for _, m := range []mailState{e.Mail, e.ReplyMail.mailState} {
			switch {
			case m.State != mailWaiting:
			case !m.NextTry.After(now):
				ready = true
			case next.IsZero() || m.NextTry.Before(next):
				next = m.NextTry
			}
		}
		if ready {
			numbers = append(numbers, number)
		}
	}
	sort.Strings(numbers)
	return numbers, next
}

func copyState(r, main *report) {
	r.Kind, r.State, r.ClosedAt, r.Case, r.FixedIn = main.Kind, main.State, main.ClosedAt, main.Case, main.FixedIn
}

// remember keeps a mail result in memory when it could not be written: a mail that went is not sent
// again and again because the disk is full.
func (st *store) remember(number string, change func(*report)) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if e := st.index[number]; e != nil {
		change(&e.report)
		e.unsaved = true
	}
}

// saveRemembered writes what remember kept, once the disk takes it again.
func (st *store) saveRemembered() {
	st.mu.Lock()
	defer st.mu.Unlock()
	for number, e := range st.index {
		if e.unsaved && st.updateLocked(number, func(*report) error { return nil }) != nil {
			return
		}
	}
}

// remove deletes a report with its pictures.
func (st *store) remove(number string) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.ok {
		return errNotReady
	}
	if _, ok := st.index[number]; !ok {
		return errNotFound
	}
	return st.removeLocked(number)
}

func (st *store) removeLocked(number string) error {
	// Reports marked as the same problem keep the state they have and stand on their own from now on.
	for other, e := range st.index {
		if e.SameAs == number {
			if err := st.updateLocked(other, func(r *report) error { r.SameAs = ""; return nil }); err != nil {
				return err
			}
		}
	}
	if err := st.removeFolder(number); err != nil {
		return err
	}
	st.forget(number)
	return nil
}

// removeFolder renames first: a report half deleted at a power cut is gone at the next start.
func (st *store) removeFolder(number string) error {
	tmp := filepath.Join(st.reports(), ".tmp-"+randomName())
	if err := os.Rename(st.folder(number), tmp); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.RemoveAll(tmp); err != nil {
		return err
	}
	return syncDir(st.reports())
}

// expire deletes the reports whose time is over: closed ones keepClosed days after closing, suspicious
// ones keepHeld days after they arrived, damaged ones keepClosed days after their last change.
func (st *store) expire(keepClosed, keepHeld int) (n int, err error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	if !st.ok {
		return 0, nil
	}
	now := st.now()
	for number, e := range st.index {
		over := !e.ClosedAt.IsZero() && !now.Before(e.ClosedAt.AddDate(0, 0, keepClosed))
		if e.Held {
			over = !now.Before(e.Received.AddDate(0, 0, keepHeld))
		}
		if !over {
			continue
		}
		if rerr := st.removeLocked(number); rerr != nil {
			err = rerr
			continue
		}
		n++
	}
	for number := range st.damaged {
		info, serr := os.Lstat(st.folder(number))
		if serr != nil || now.Before(info.ModTime().AddDate(0, 0, keepClosed)) {
			continue
		}
		size := folderSize(st.folder(number))
		if rerr := st.removeFolder(number); rerr != nil {
			err = rerr
			continue
		}
		delete(st.damaged, number)
		st.other -= size
		n++
	}
	return n, err
}

// list returns the entries, newest first.
func (st *store) list(held bool) []entry {
	st.mu.Lock()
	out := make([]entry, 0, len(st.index))
	for _, e := range st.index {
		if e.Held == held {
			out = append(out, *e)
		}
	}
	st.mu.Unlock()
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Received.Equal(out[j].Received) {
			return out[i].Received.After(out[j].Received)
		}
		return out[i].Number > out[j].Number
	})
	return out
}

func (st *store) counts() (list, held int) {
	st.mu.Lock()
	defer st.mu.Unlock()
	for _, e := range st.index {
		if e.Held {
			held++
		} else {
			list++
		}
	}
	return list, held
}

func (st *store) damagedReports() []string {
	st.mu.Lock()
	defer st.mu.Unlock()
	out := make([]string, 0, len(st.damaged))
	for number := range st.damaged {
		out = append(out, number)
	}
	sort.Strings(out)
	return out
}

// picture reads a stored picture of a report, counted from 0.
func (st *store) picture(number string, i int) (picture, []byte, error) {
	st.mu.Lock()
	e := st.index[number]
	var p picture
	if e != nil && i >= 0 && i < len(e.Pictures) {
		p = e.Pictures[i]
	}
	st.mu.Unlock()
	if p.File == "" {
		return p, nil, errNotFound
	}
	data, err := readRegular(filepath.Join(st.folder(number), p.File), maxStoredFile)
	return p, data, err
}

// repeated: the same long text came in another report within the last seven days.
func (st *store) repeated(f form, now time.Time) bool {
	text := textPrint(f)
	if text == [32]byte{} {
		return false
	}
	since := now.AddDate(0, 0, -7)
	st.mu.Lock()
	defer st.mu.Unlock()
	for _, old := range st.index {
		if old.text == text && !old.Received.Before(since) {
			return true
		}
	}
	return false
}

func (st *store) getNotice() notice {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.notice
}

func (st *store) setNotice(change func(*notice)) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	change(&st.notice)
	if !st.ok {
		return errNotReady
	}
	data, err := json.Marshal(st.notice)
	if err != nil {
		return err
	}
	return st.write(filepath.Join(st.dir, "notice.json"), append(data, '\n'))
}
