package virusdoor

import (
	"bufio"
	"encoding/binary"
	"errors"
	"io"
	"time"
)

// The part of the scanner's own protocol (clamd(8)) that passes the door:
// PING, VERSION and INSTREAM, each plain, as z<command>\0 or as n<command>\n.
// What the scanner receives is written here and never copied from the client,
// apart from the bytes of the file, and those only in chunks made here.
//
// Tarayıcıya giden her şey burada yazılır; istemciden yalnız dosyanın baytları
// alınır, onlar da burada kurulan parçalarla.
const (
	commandPing    = "PING"
	commandVersion = "VERSION"
	commandScan    = "INSTREAM"

	// maxCommand is longer than any command that passes.
	maxCommand = 16
	// chunkSize is the largest chunk handed to the scanner.
	chunkSize = 64 << 10
)

var (
	errRefused  = errors.New("not one of the commands that pass")
	errTooLarge = errors.New("larger than the limit")
	errClient   = errors.New("the program ended or sent something malformed")
	errScanner  = errors.New("the scanner did not take the file")
)

// readCommand reads the one command of a connection. end is what ends the
// answer: the byte the client chose.
func readCommand(r *bufio.Reader) (command string, end byte, err error) {
	end = '\n'
	first, err := r.ReadByte()
	if err != nil {
		return "", end, errClient
	}
	plain := false
	switch first {
	case 'z':
		end = 0
	case 'n':
	default:
		plain = true
		_ = r.UnreadByte()
	}
	var line []byte
	for {
		// A plain PING or VERSION may come without its line end.
		if plain && r.Buffered() == 0 && (string(line) == commandPing || string(line) == commandVersion) {
			return string(line), end, nil
		}
		next, err := r.ReadByte()
		if err != nil {
			return "", end, errClient
		}
		if next == end {
			break
		}
		if line = append(line, next); len(line) > maxCommand {
			return "", end, errRefused
		}
	}
	if n := len(line); plain && n > 0 && line[n-1] == '\r' {
		line = line[:n-1]
	}
	switch command = string(line); command {
	case commandPing, commandVersion:
		if r.Buffered() > 0 {
			return "", end, errRefused // a second command behind the first
		}
		return command, end, nil
	case commandScan:
		return command, end, nil
	}
	return "", end, errRefused
}

// copyFile reads the client's chunks (a length of four bytes and that many
// bytes, ended by the length zero) and hands the file on in chunks of its
// own, each complete. The closing zero is NOT written: with it the scan
// starts, and the caller decides when. Memory is buf, whatever a length says.
func copyFile(scanner io.Writer, client io.Reader, limit int64, buf []byte, keepWarm time.Duration) error {
	filled, left, sent := 4, limit, time.Now()
	flush := func() error {
		if filled == 4 {
			return nil
		}
		binary.BigEndian.PutUint32(buf, uint32(filled-4))
		if _, err := scanner.Write(buf[:filled]); err != nil {
			return errScanner
		}
		filled, sent = 4, time.Now()
		return nil
	}
	head := make([]byte, 4)
	for {
		if _, err := io.ReadFull(client, head); err != nil {
			return errClient
		}
		size := int64(binary.BigEndian.Uint32(head))
		if size == 0 {
			return flush()
		}
		if size > left {
			return errTooLarge
		}
		left -= size
		for size > 0 {
			n, err := client.Read(buf[filled:min(int64(len(buf)), int64(filled)+size)])
			filled, size = filled+n, size-int64(n)
			if err != nil && size > 0 {
				return errClient
			}
			// A slow client's bytes go on before the scanner gives up on it.
			if filled == len(buf) || time.Since(sent) > keepWarm {
				if err := flush(); err != nil {
					return err
				}
			}
		}
	}
}
