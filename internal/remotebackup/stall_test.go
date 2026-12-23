package remotebackup

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A storage that stops in the middle, one that is only slow, and a listing
// that never ends.

func stallSoon(t *testing.T, after time.Duration) {
	before := stallAfter
	stallAfter = after
	t.Cleanup(func() { stallAfter = before })
}

func s3Of(t *testing.T, handler http.HandlerFunc) PartStore {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	store, err := NewS3(S3Config{Endpoint: server.URL, Region: "eu-central-1", Bucket: "bucket", AccessKeyID: "AKIDTEST",
		SecretAccessKey: "very-secret-value-123", RetryDelay: time.Millisecond, Attempts: 2, allowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	return store.(PartStore)
}

func soon(t *testing.T, what string, do func() error) {
	t.Helper()
	ended := make(chan error, 1)
	go func() { ended <- do() }()
	select {
	case err := <-ended:
		if KindOf(err) != KindNetwork && KindOf(err) != KindProvider {
			t.Errorf("%s: %v", what, err)
		}
	case <-time.After(20 * time.Second):
		t.Fatalf("%s: it still waits", what)
	}
}

func TestS3ThatStopsIsBrokenOff(t *testing.T) {
	stallSoon(t, 200*time.Millisecond)
	hold := make(chan struct{})
	defer close(hold)
	head := s3Of(t, func(_ http.ResponseWriter, r *http.Request) { _, _ = io.Copy(io.Discard, r.Body); <-hold })
	body := s3Of(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = w.Write([]byte("begun"))
		w.(http.Flusher).Flush()
		<-hold
	})
	soon(t, "no answer", func() error { return head.Delete(t.Context(), "a/b") })
	soon(t, "a listing without an end of its body", func() error { _, err := body.List(t.Context(), "a/"); return err })
	soon(t, "a body that stops", func() error {
		read, err := body.Get(t.Context(), "a/b")
		if err != nil {
			return err
		}
		defer read.Close()
		_, err = io.ReadAll(read)
		return err
	})
}

func TestS3ThatIsSlowGoesOn(t *testing.T) {
	stallSoon(t, 400*time.Millisecond)
	store := s3Of(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "10")
		for range 10 {
			_, _ = w.Write([]byte("x"))
			w.(http.Flusher).Flush()
			time.Sleep(100 * time.Millisecond)
		}
	})
	read, err := store.Get(t.Context(), "a/b")
	if err != nil {
		t.Fatal(err)
	}
	defer read.Close()
	time.Sleep(600 * time.Millisecond) // whoever reads may be slow as well
	if got, err := io.ReadAll(read); err != nil || string(got) != strings.Repeat("x", 10) {
		t.Fatalf("a slow answer: %q, %v", got, err)
	}
	if size := read.(interface{ Size() int64 }).Size(); size != 10 {
		t.Fatalf("announced: %d", size)
	}
}

func TestListingsEnd(t *testing.T) {
	pages := 0
	store := s3Of(t, func(w http.ResponseWriter, _ *http.Request) {
		pages++
		_, _ = io.WriteString(w, "<ListBucketResult><IsTruncated>true</IsTruncated><NextContinuationToken>more</NextContinuationToken></ListBucketResult>")
	})
	soon(t, "an endless listing", func() error { _, err := store.List(t.Context(), "a/"); return err })
	if pages != s3MaxPages {
		t.Errorf("%d pages were read", pages)
	}
	server := startFakeSFTP(t, true)
	sftp, err := DialSFTP(testCtx(t), server.config())
	if err != nil {
		t.Fatal(err)
	}
	defer sftp.Close()
	server.emptyLists.Store(true)
	soon(t, "an endless folder", func() error { _, err := sftp.List(testCtx(t), "a/"); return err })
}

func TestSFTPThatHangsIsBrokenOff(t *testing.T) {
	usual := stallAfter
	for name, typ := range map[string]int32{"stat": fxpLstat, "open": fxpOpen, "read": fxpRead, "write": fxpWrite, "remove": fxpRemove, "list": fxpReaddir} {
		// The short limit is for the request that hangs only: a busy machine may
		// take longer than that to answer one of the setup.
		stallAfter = usual
		server := startFakeSFTP(t, true)
		store, err := DialSFTP(testCtx(t), server.config())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := store.Put(testCtx(t), "a/b", strings.NewReader("x")); err != nil {
			t.Fatal(err)
		}
		server.hang.Store(typ)
		stallSoon(t, 200*time.Millisecond)
		soon(t, name, func() error {
			switch name {
			case "write":
				_, err := store.Put(testCtx(t), "a/c", strings.NewReader("x"))
				return err
			case "remove":
				return store.Delete(testCtx(t), "a/b")
			case "list":
				_, err := store.List(testCtx(t), "a/")
				return err
			}
			read, err := store.Get(testCtx(t), "a/b")
			if err == nil {
				_, err = io.ReadAll(read)
			}
			return err
		})
		store.Close()
	}
}

// Half files of ours go when they are older than asked, or with the folder;
// nobody else's hidden file does.
func TestHalfFilesOfBrokenUploadsGo(t *testing.T) {
	server := startFakeSFTP(t, true)
	store, err := DialSFTP(testCtx(t), server.config())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.Put(testCtx(t), "box/data/ab/whole", strings.NewReader("x")); err != nil {
		t.Fatal(err)
	}
	dir := server.local("/backups/box/data/ab")
	write := func(name string, age time.Duration) string {
		file := filepath.Join(dir, name)
		if err := os.WriteFile(file, []byte("half"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(file, time.Now().Add(-age), time.Now().Add(-age)); err != nil {
			t.Fatal(err)
		}
		return file
	}
	old, young, other := write(".whole.partial-0123456789abcdef", 25*time.Hour), write(".whole.partial-fedcba9876543210", time.Hour), write(".profile", 99*time.Hour)
	there := func(file string) bool { _, err := os.Lstat(file); return err == nil }
	half := store.(PartStore)
	if err := half.RemovePartials(testCtx(t), "box", 24*time.Hour); err != nil || there(old) || !there(young) || !there(other) || !there(filepath.Join(dir, "whole")) {
		t.Fatalf("older than a day: %v, old %v, young %v, other %v", err, there(old), there(young), there(other))
	}
	if err := os.Remove(other); err != nil {
		t.Fatal(err)
	}
	if err := half.RemoveFolder(testCtx(t), "box"); err != nil || there(young) || !there(filepath.Join(dir, "whole")) {
		t.Fatalf("with the store: %v", err)
	}
	if err := store.Delete(testCtx(t), "box/data/ab/whole"); err != nil {
		t.Fatal(err)
	}
	write(".whole.partial-0123456789abcdef", 0)
	if err := half.RemoveFolder(testCtx(t), "box"); err != nil || there(server.local("/backups/box")) {
		t.Fatalf("the folder stayed: %v", err)
	}
}
