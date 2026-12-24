package virusdoor

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"io"
	"testing"
	"time"
)

// FuzzClient reads whatever a client may send as the door does and holds what
// the scanner would get against the rules: one of three commands, whole chunks
// of at most chunkSize, never more than the limit, never a closing zero, and
// exactly the bytes the client framed.
func FuzzClient(f *testing.F) {
	f.Add([]byte("zPING\x00"))
	f.Add([]byte("PING"))
	f.Add([]byte("nVERSION\nnSHUTDOWN\n"))
	f.Add([]byte("zINSTREAM\x00\x00\x00\x00\x03abc\x00\x00\x00\x00"))
	f.Add([]byte("INSTREAM\r\n\x00\x00\x00\x03abc\x00\x00\x00\x01"))
	f.Add([]byte("nINSTREAM\n\xff\xff\xff\xffabc"))
	f.Add(append([]byte("zINSTREAM\x00\x00\x00\x04\x00"), bytes.Repeat([]byte("x"), 1100)...))
	const limit = 1000
	f.Fuzz(func(t *testing.T, sent []byte) {
		r := bufio.NewReaderSize(bytes.NewReader(sent), 16)
		command, end, err := readCommand(r)
		if end != 0 && end != '\n' {
			t.Fatalf("the answer would end with %q", end)
		}
		if err != nil {
			if command != "" {
				t.Fatalf("refused, and yet %q", command)
			}
			return
		}
		if command == commandPing || command == commandVersion {
			return
		}
		if command != commandScan {
			t.Fatalf("%q passed", command)
		}
		rest, _ := io.ReadAll(r)
		var got bytes.Buffer
		const small = 64
		err = copyFile(&got, bytes.NewReader(rest), limit, make([]byte, 4+small), time.Hour)
		var file []byte
		for out := got.Bytes(); len(out) > 0; {
			if len(out) < 4 {
				t.Fatal("half a length was handed on")
			}
			size := int(binary.BigEndian.Uint32(out))
			if size == 0 || size > small || len(out) < 4+size {
				t.Fatalf("a chunk of %d bytes with %d behind it", size, len(out)-4)
			}
			file, out = append(file, out[4:4+size]...), out[4+size:]
		}
		want, wantErr := framed(rest, limit)
		if err != wantErr {
			t.Fatalf("ended with %v, want %v", err, wantErr)
		}
		if len(file) > limit || (err == nil && !bytes.Equal(file, want)) || !bytes.HasPrefix(want, file) {
			t.Fatalf("%d bytes were handed on of %d", len(file), len(want))
		}
	})
}

// framed is the plain reading of the client's chunks.
func framed(in []byte, limit int) (file []byte, err error) {
	for {
		if len(in) < 4 {
			return file, errClient
		}
		size := int64(binary.BigEndian.Uint32(in))
		in = in[4:]
		switch {
		case size == 0:
			return file, nil
		case size > int64(limit-len(file)):
			return file, errTooLarge
		case size > int64(len(in)):
			return append(file, in...), errClient
		}
		file, in = append(file, in[:size]...), in[size:]
	}
}

func TestAnUnterminatedCommandEndsWithTheClient(t *testing.T) {
	for _, sent := range []string{"", "z", "zPING", "nVERSION", "INSTREAM", "PIN"} {
		if command, _, err := readCommand(bufio.NewReader(bytes.NewReader([]byte(sent)))); err != errClient {
			t.Errorf("%q: %q, %v", sent, command, err)
		}
	}
}
