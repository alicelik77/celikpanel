package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// fastCGIPing asks a PHP-FPM pool's own ping page through its socket, the way
// the web server reaches it (R3a: a site's own PHP service is proven to
// answer before a vhost names its socket). It sends one FastCGI responder
// request for path and expects "pong", PHP-FPM's ping.response default. It
// runs no PHP file and reads nothing of the site.
//
// fastCGIPing, PHP-FPM havuzunun kendi ping sayfasını soket üzerinden sorar ve
// "pong" yanıtını bekler; sitenin hiçbir PHP dosyası çalıştırılmaz.
func fastCGIPing(socket, path string) error {
	conn, err := net.DialTimeout("unix", socket, 3*time.Second)
	if err != nil {
		return fmt.Errorf("the socket %s does not accept a connection: %v", socket, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))

	var req bytes.Buffer
	writeFastCGIRecord(&req, fcgiBeginRequest, []byte{0, fcgiResponder, 0, 0, 0, 0, 0, 0})
	var params bytes.Buffer
	for _, kv := range [][2]string{
		{"GATEWAY_INTERFACE", "CGI/1.1"},
		{"REQUEST_METHOD", "GET"},
		{"SCRIPT_NAME", path},
		{"SCRIPT_FILENAME", path},
		{"REQUEST_URI", path},
		{"QUERY_STRING", ""},
		{"SERVER_PROTOCOL", "HTTP/1.1"},
	} {
		writeFastCGIPair(&params, kv[0], kv[1])
	}
	writeFastCGIRecord(&req, fcgiParams, params.Bytes())
	writeFastCGIRecord(&req, fcgiParams, nil)
	writeFastCGIRecord(&req, fcgiStdin, nil)
	if _, err := conn.Write(req.Bytes()); err != nil {
		return fmt.Errorf("the request could not be sent: %v", err)
	}

	var stdout, stderr bytes.Buffer
	header := make([]byte, 8)
	for {
		if _, err := io.ReadFull(conn, header); err != nil {
			return fmt.Errorf("the answer ended early: %v", err)
		}
		kind := header[1]
		length := int(binary.BigEndian.Uint16(header[4:6]))
		padding := int(header[6])
		body := make([]byte, length+padding)
		if _, err := io.ReadFull(conn, body); err != nil {
			return fmt.Errorf("the answer ended early: %v", err)
		}
		body = body[:length]
		switch kind {
		case fcgiStdout:
			if stdout.Len()+len(body) > 64<<10 {
				return errors.New("the answer is too long for a ping")
			}
			stdout.Write(body)
		case fcgiStderr:
			if stderr.Len() < 1024 {
				stderr.Write(body)
			}
		case fcgiEndRequest:
			return fastCGIPingAnswer(stdout.String(), stderr.String())
		}
	}
}

// fastCGIPingAnswer checks a ping's answer: no error status, body "pong".
func fastCGIPingAnswer(out, errText string) error {
	head, body, found := strings.Cut(out, "\r\n\r\n")
	if !found {
		head, body, found = strings.Cut(out, "\n\n")
	}
	if !found {
		return fmt.Errorf("the answer has no body (%q)", pingLine(out))
	}
	for _, line := range strings.Split(head, "\n") {
		name, value, _ := strings.Cut(strings.TrimSpace(line), ":")
		if strings.EqualFold(name, "Status") && !strings.HasPrefix(strings.TrimSpace(value), "200") {
			return fmt.Errorf("the ping answered %s %s", strings.TrimSpace(value), pingLine(errText))
		}
	}
	if strings.TrimSpace(body) != "pong" {
		return fmt.Errorf("the ping answered %q, not pong %s", pingLine(body), pingLine(errText))
	}
	return nil
}

func pingLine(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	if len(s) > 200 {
		s = s[:200]
	}
	return s
}

const (
	fcgiBeginRequest = 1
	fcgiEndRequest   = 3
	fcgiParams       = 4
	fcgiStdin        = 5
	fcgiStdout       = 6
	fcgiStderr       = 7
	fcgiResponder    = 1
)

func writeFastCGIRecord(w *bytes.Buffer, kind byte, content []byte) {
	padding := (8 - len(content)%8) % 8
	w.Write([]byte{1, kind, 0, 1, byte(len(content) >> 8), byte(len(content)), byte(padding), 0})
	w.Write(content)
	w.Write(make([]byte, padding))
}

func writeFastCGIPair(w *bytes.Buffer, name, value string) {
	for _, n := range []int{len(name), len(value)} {
		if n < 128 {
			w.WriteByte(byte(n))
		} else {
			w.Write([]byte{byte(n>>24) | 0x80, byte(n >> 16), byte(n >> 8), byte(n)})
		}
	}
	w.WriteString(name)
	w.WriteString(value)
}
