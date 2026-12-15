package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"golang.org/x/term"

	"github.com/alicelik/celikpanel/internal/operatorsign"
)

// errInterrupted: the passphrase entry was stopped (Ctrl+C); nothing is written.
var errInterrupted = errors.New("interrupted")

// maxVisibleLine bounds a passphrase, hidden or shown.
const maxVisibleLine = 1024

// The sentence said when the entry is stopped; the run then ends with 130.
const (
	stoppedEN = "Stopped; nothing was written."
	stoppedTR = "Durduruldu; hiçbir şey yazılmadı."
)

// terminalRead reads one passphrase from the terminal, with echo (--show) or
// without. It never trusts the terminal mode it inherits: a console left
// without echo and without line input (for example by an earlier program
// stopped with Ctrl+C) would otherwise swallow what is typed and never end
// the line. It sets the mode it needs itself (raw: every key arrives as it is
// typed), echoes and edits the line on its own, and restores the earlier mode
// afterwards, also when it is stopped by Ctrl+C or a signal.
//
// Terminalin devraldığı kipine güvenmez: kendi kipini kurar, satırı kendisi
// gösterir ve düzenler, bitince (Ctrl+C ile durdurulsa da) önceki kipi geri koyar.
func terminalRead(label string, echo bool) ([]byte, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil, errors.New("not a terminal")
	}
	fmt.Fprint(os.Stderr, label)
	earlier, err := term.MakeRaw(fd)
	if err != nil {
		fmt.Fprintln(os.Stderr)
		return nil, err
	}
	restore := sync.OnceFunc(func() { _ = term.Restore(fd, earlier) })
	defer restore()
	// A signal (Ctrl+Break, or Ctrl+C where the terminal still sends it as one)
	// restores the earlier mode before the run ends.
	interrupted := make(chan os.Signal, 1)
	finished := make(chan struct{})
	signal.Notify(interrupted, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case <-interrupted:
			restore()
			fmt.Fprintln(os.Stderr)
			say(os.Stderr, stoppedEN, stoppedTR)
			os.Exit(130)
		case <-finished:
		}
	}()
	line, err := editLine(stdinLines, os.Stderr, echo)
	signal.Stop(interrupted)
	close(finished)
	restore()
	fmt.Fprintln(os.Stderr)
	return line, err
}

// lineSource is the terminal the lines of one run are read from. afterCR
// records that the previous line ended with CR: a terminal that sends CR LF
// for Enter leaves the LF to be read first at the next prompt, and that LF is
// the rest of the earlier Enter, not the end of the next line.
type lineSource struct {
	r       io.Reader
	afterCR bool
}

// stdinLines is the run's terminal, shared by every prompt of the run.
var stdinLines = &lineSource{r: os.Stdin}

// editLine reads one line from a terminal in raw mode, byte by byte (no
// buffer keeps a copy). Enter ends it whether it arrives as CR, LF or CR LF
// (a LF read first, right after the CR that ended the previous line, is
// skipped); Backspace (BS or DEL) removes the last character, Ctrl+U the
// whole line; Ctrl+C stops with errInterrupted; terminal key sequences
// (arrows and the like) are ignored, as are other control characters. With
// echo, each character is shown as it is typed; without, nothing is.
func editLine(src *lineSource, w io.Writer, echo bool) ([]byte, error) {
	r := src.r
	skipLF := src.afterCR
	src.afterCR = false
	line := make([]byte, 0, maxVisibleLine)
	one := make([]byte, 1)
	defer operatorsign.Wipe(one)
	escape := 0 // 1: after ESC; 2: inside a key sequence
	erase := func(i int) {
		if echo {
			for range countRunes(line[i:]) {
				fmt.Fprint(w, "\b \b")
			}
		}
		operatorsign.Wipe(line[i:])
		line = line[:i]
	}
	for {
		n, err := r.Read(one)
		if n == 1 {
			b := one[0]
			if skipLF {
				skipLF = false
				if b == '\n' {
					continue
				}
			}
			switch {
			case escape == 2:
				if b >= 0x40 && b <= 0x7e {
					escape = 0
				}
				continue
			case escape == 1:
				escape = 0
				if b == '[' || b == 'O' {
					escape = 2
					continue
				}
			}
			switch {
			case b == '\r' || b == '\n':
				src.afterCR = b == '\r'
				return line, nil
			case b == 0x03:
				operatorsign.Wipe(line)
				return nil, errInterrupted
			case b == 0x1b:
				escape = 1
			case b == 0x08 || b == 0x7f:
				if len(line) > 0 {
					i := len(line) - 1
					for i > 0 && line[i]&0xc0 == 0x80 {
						i--
					}
					erase(i)
				}
			case b == 0x15:
				erase(0)
			case b < 0x20:
			default:
				if len(line) == maxVisibleLine {
					operatorsign.Wipe(line)
					return nil, errors.New("line too long")
				}
				line = append(line, b)
				if echo {
					_, _ = w.Write(one)
				}
			}
		}
		if err == io.EOF && len(line) > 0 {
			return line, nil
		}
		if err != nil {
			operatorsign.Wipe(line)
			return nil, err
		}
	}
}

// countRunes counts the characters (not the bytes) of b, so Backspace on the
// screen erases as many places as were shown.
func countRunes(b []byte) int {
	n := 0
	for _, c := range b {
		if c&0xc0 != 0x80 {
			n++
		}
	}
	return n
}
