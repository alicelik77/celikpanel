package remotebackup

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"
)

// Reading a part of an object, and taking a folder away once it is empty
// (23 Dec 2026, remote copies of mail). The backup engine of the mail copies
// reads small parts of large objects (internal/enginebridge); a site's
// backup is always read whole. Both kinds of destination offer both.
//
// Bir nesnenin bir bölümünü okumak ve boşalan klasörü kaldırmak: posta
// kopyalarının yedek programı büyük nesnelerin küçük bölümlerini okur.

// PartStore is a Store that can also read a part of an object.
type PartStore interface {
	Store
	// GetPart opens length bytes of the object from offset on; length < 0
	// reads to its end. A part that begins behind the end is an error.
	GetPart(ctx context.Context, key string, offset, length int64) (io.ReadCloser, error)
	// RemoveFolder removes the folders under prefix that hold nothing, the
	// deepest first, and prefix itself. Object storage has no folders:
	// nothing is done there. What is not empty stays and is no error.
	RemoveFolder(ctx context.Context, prefix string) error
}

func (s *s3Store) GetPart(ctx context.Context, key string, offset, length int64) (io.ReadCloser, error) {
	if !validKey(key) || offset < 0 {
		return nil, newError(KindConfig, "get", "invalid object key or part", nil)
	}
	if length == 0 {
		return io.NopCloser(strings.NewReader("")), nil
	}
	part := "bytes=" + strconv.FormatInt(offset, 10) + "-"
	if length > 0 {
		part += strconv.FormatInt(offset+length-1, 10)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	resp, err := s.do(ctx, "get", s3Request{method: http.MethodGet, key: s.full(key), headers: map[string]string{"range": part}}, false)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusPartialContent {
		// A storage that ignores the range sends the whole object: the part
		// is taken from it.
		if _, err := io.CopyN(io.Discard, resp.Body, offset); err != nil {
			resp.Body.Close()
			return nil, newError(KindNetwork, "get", "the storage did not send the asked part", nil)
		}
	}
	body := &s3Body{rc: resp.Body}
	if length < 0 {
		return body, nil
	}
	return &partReader{Reader: io.LimitReader(body, length), close: body.Close}, nil
}

func (s *s3Store) RemoveFolder(context.Context, string) error { return nil }

type partReader struct {
	io.Reader
	close func() error
}

func (p *partReader) Close() error { return p.close() }

func (s *sftpStore) GetPart(ctx context.Context, key string, offset, length int64) (io.ReadCloser, error) {
	if offset < 0 {
		return nil, newError(KindConfig, "get", "invalid part", nil)
	}
	rc, err := s.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	rc.(*sftpReadCloser).off = uint64(offset)
	if length < 0 {
		return rc, nil
	}
	return &partReader{Reader: io.LimitReader(rc, length), close: rc.Close}, nil
}

const fxpRmdir = 15

func (s *sftpStore) RemoveFolder(ctx context.Context, prefix string) error {
	const op = "delete"
	if !validKey(prefix) {
		return newError(KindConfig, op, "invalid folder", nil)
	}
	scanned := 0
	var walk func(rel string) error
	walk = func(rel string) error {
		entries, err := s.readDirAll(ctx, op, s.remote(rel), &scanned)
		if err != nil {
			if KindOf(err) == KindNotFound {
				return nil
			}
			return err
		}
		for _, e := range entries {
			child := path.Join(rel, e.name)
			if e.attrs.isDir() && validKey(child) {
				if err := walk(child); err != nil {
					return err
				}
			}
		}
		err = s.conn.simple(op, rel, fxpRmdir, func(b *sftpBuf) { b.str(s.remote(rel)) })
		var known *Error
		if errors.As(err, &known) && known.Kind != KindNetwork {
			return nil // not empty, or not allowed: it stays
		}
		return err
	}
	return s.guard(ctx, op, func() error { return walk(prefix) })
}
