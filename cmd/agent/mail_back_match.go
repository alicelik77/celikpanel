package main

import (
	"crypto/sha256"
	"hash/maphash"
	"io"
	"os"
	"slices"
	"strings"
)

// Whether a message of a copy is in the mailbox (23 Dec 2026):
//
//  1. by file: the mailbox has its file or its file name, in any folder;
//  2. by its words: the mailbox has a message with the same Message-ID, Date,
//     From and Subject;
//  3. by its content, where the words cannot tell: one of the four is
//     missing, or the Message-ID is found more than once. A scanner that gives
//     every message one Message-ID, or a message sent to oneself (once under
//     Sent, once in the inbox), is told apart that way.
//
// A message once counted as there by 1 stands for itself only: it never makes
// another message of the copy count as there by 2.
//
// Kopyadaki bir ileti kutuda mı: önce dosyasından, sonra dört alandan, onlar
// yetmezse içeriğinden anlaşılır.

// What was read of a message of the mailbox.
const (
	mailBackHeaderRead uint8 = 1 << iota
	mailBackContentRead
	mailBackInCopy // the copy has it too, by its file name
)

// mailBackPresent is what a mailbox holds now: the file numbers and names of
// its messages and, of those that could be one of the missing, who they are.
// A second look adds only what is new since.
type mailBackPresent struct {
	seed  maphash.Seed
	files map[uint64]bool // true: the copy has this file too
	names map[uint64]uint8
	// same is kept for each Message-ID of a message whose file is missing.
	same map[uint64]*mailBackSameID
	// sizes and contents: only a message of the size of one its content
	// decides is read to its end.
	sizes    map[int64]struct{}
	contents map[uint64]struct{}
	held     int64
	grow     func(int64) error
	step     func()
}

type mailBackSameID struct {
	copied int // missing files of the copy with this Message-ID
	box    []mailBackSameBox
}

type mailBackSameBox struct {
	words  uint64
	inCopy bool
}

func newMailBackPresent(grow func(int64) error) *mailBackPresent {
	return &mailBackPresent{seed: maphash.MakeSeed(), files: map[uint64]bool{}, names: map[uint64]uint8{}, same: map[uint64]*mailBackSameID{},
		sizes: map[int64]struct{}{}, contents: map[uint64]struct{}{}, grow: grow, step: func() {}}
}

func (p *mailBackPresent) key(text string) uint64 { return maphash.String(p.seed, text) }

func (p *mailBackPresent) more() error {
	p.held++
	return p.grow(1)
}

// addFile notes a message's file.
func (p *mailBackPresent) addFile(base string, inode uint64) error {
	key := p.key(base)
	if _, known := p.names[key]; !known {
		p.names[key] = 0
		if err := p.more(); err != nil {
			return err
		}
	}
	if _, known := p.files[inode]; !known {
		p.files[inode] = false
		return p.more()
	}
	return nil
}

// hasFile: the mailbox has this file of the copy. It is noted, so that it
// stands for this message and no other.
func (p *mailBackPresent) hasFile(base string, inode uint64) bool {
	key := p.key(base)
	read, sameName := p.names[key]
	if sameName {
		p.names[key] = read | mailBackInCopy
	}
	_, sameFile := p.files[inode]
	if sameFile {
		p.files[inode] = true
	}
	return sameName || sameFile
}

// want notes a missing message of the copy; first: its file was not noted
// under another folder.
func (p *mailBackPresent) want(row *mailBackRow, header []byte, first bool) {
	row.id, row.who = p.words(header)
	row.content = row.id == 0
	if row.content {
		return
	}
	one := p.same[row.id]
	if one == nil {
		one = &mailBackSameID{}
		p.same[row.id] = one
	}
	if first {
		one.copied++
	}
}

// words is a message's Message-ID and all four fields as keys; 0 when one of
// them is missing.
func (p *mailBackPresent) words(header []byte) (id, all uint64) {
	fields := []string{normalizeMessageID(mailBackField(header, "message-id"))}
	if fields[0] == "<>" {
		return 0, 0
	}
	for _, name := range []string{"date", "from", "subject"} {
		fields = append(fields, mailBackField(header, name))
	}
	if slices.Contains(fields, "") {
		return 0, 0
	}
	return max(p.key("id:"+fields[0]), 1), p.key(strings.Join(fields, "\x00"))
}

// twice: this Message-ID does not name one message.
func (p *mailBackPresent) twice(id uint64) bool {
	one := p.same[id]
	copied := one.copied
	for _, box := range one.box {
		if box.inCopy {
			copied++
		}
	}
	return copied > 1 || len(one.box) > 1
}

// holds: the message is in the mailbox.
func (p *mailBackPresent) holds(row mailBackRow) bool {
	if row.content {
		_, there := p.contents[row.who]
		return there
	}
	return slices.ContainsFunc(p.same[row.id].box, func(box mailBackSameBox) bool { return box.words == row.who })
}

// read notes who one message of the mailbox is, as far as need asks and it
// was not read yet.
func (p *mailBackPresent) read(file *os.File, base string, inode uint64, size int64, need uint8) error {
	key := p.key(base)
	need &^= p.names[key]
	if need&mailBackHeaderRead != 0 {
		header, err := readMailBackHeader(file)
		if err != nil {
			return err
		}
		if id, words := p.words(header); id != 0 && p.same[id] != nil {
			p.same[id].box = append(p.same[id].box, mailBackSameBox{words, p.files[inode] || p.names[key]&mailBackInCopy != 0})
			if err := p.more(); err != nil {
				return err
			}
		}
	}
	if _, wanted := p.sizes[size]; need&mailBackContentRead != 0 && wanted {
		content, err := p.content(file)
		if err != nil {
			return err
		}
		if _, known := p.contents[content]; !known {
			p.contents[content] = struct{}{}
			if err := p.more(); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p *mailBackPresent) content(file io.ReadSeeker) (uint64, error) {
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return 0, err
	}
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return 0, err
	}
	return p.key(string(sum.Sum(nil))), nil
}

// need is what a later look reads of messages that are new since.
func (p *mailBackPresent) need() uint8 {
	if len(p.sizes) > 0 {
		return mailBackHeaderRead | mailBackContentRead
	}
	return mailBackHeaderRead
}
