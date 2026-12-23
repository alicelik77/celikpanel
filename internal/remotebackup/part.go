package remotebackup

import (
	"context"
	"errors"
	"io"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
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
	// The half files of uploads that broke off go with them.
	RemoveFolder(ctx context.Context, prefix string) error
	// RemovePartials removes, below prefix, the half files that uploads of
	// this program left when the connection broke, once they are older than
	// that. Object storage keeps no such files: nothing is done there.
	RemovePartials(ctx context.Context, prefix string, older time.Duration) error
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
	size := resp.ContentLength
	if resp.StatusCode != http.StatusPartialContent && size >= 0 {
		size = max(0, size-offset)
	}
	body := &s3Body{rc: resp.Body, size: size}
	if length < 0 {
		return body, nil
	}
	return &partReader{Reader: io.LimitReader(body, length), close: body.Close}, nil
}

func (s *s3Store) RemoveFolder(context.Context, string) error { return nil }

func (s *s3Store) RemovePartials(context.Context, string, time.Duration) error { return nil }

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

// partialName is what tempName makes.
var partialName = regexp.MustCompile(`^\..+\.partial-[0-9a-f]{16}$`)

func (s *sftpStore) RemoveFolder(ctx context.Context, prefix string) error {
	return s.tidy(ctx, prefix, 0, true)
}

func (s *sftpStore) RemovePartials(ctx context.Context, prefix string, older time.Duration) error {
	return s.tidy(ctx, prefix, older, false)
}

// tidy walks the folders under prefix, removes the half files older than that
// and, with folders, every folder that is empty then.
func (s *sftpStore) tidy(ctx context.Context, prefix string, older time.Duration, folders bool) error {
	const op = "delete"
	if !validKey(prefix) {
		return newError(KindConfig, op, "invalid folder", nil)
	}
	scanned := 0
	// What the server refuses (not empty, not allowed) stays and is no error.
	refused := func(err error) error {
		var known *Error
		if errors.As(err, &known) && known.Kind != KindNetwork {
			return nil
		}
		return err
	}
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
			switch {
			case partialName.MatchString(e.name) && !strings.Contains(e.name, "/") && e.attrs.isRegular():
				if at := e.attrs.modified(); older == 0 || !at.IsZero() && time.Since(at) > older {
					if err := refused(s.conn.remove(op, s.remote(child))); err != nil {
						return err
					}
				}
			case e.attrs.isDir() && validKey(child):
				if err := walk(child); err != nil {
					return err
				}
			}
		}
		if !folders {
			return nil
		}
		return refused(s.conn.simple(op, rel, fxpRmdir, func(b *sftpBuf) { b.str(s.remote(rel)) }))
	}
	return s.guard(ctx, op, func() error { return walk(prefix) })
}
