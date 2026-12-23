package remotebackup

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func readPart(t *testing.T, store Store, key string, offset, length int64) string {
	t.Helper()
	body, err := store.(PartStore).GetPart(testCtx(t), key, offset, length)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	data, err := io.ReadAll(body)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func testParts(t *testing.T, store Store) {
	t.Helper()
	const key, content = "srv/mail-00000000/a.test-d1/box-a-m1/data/ab/object", "0123456789abcdef"
	if _, err := store.Put(testCtx(t), key, strings.NewReader(content)); err != nil {
		t.Fatal(err)
	}
	for _, one := range []struct {
		offset, length int64
		want           string
	}{{0, -1, content}, {4, 5, "45678"}, {10, -1, "abcdef"}, {15, 1, "f"}, {3, 0, ""}} {
		if got := readPart(t, store, key, one.offset, one.length); got != one.want {
			t.Errorf("%d+%d = %q, want %q", one.offset, one.length, got, one.want)
		}
	}
	if _, err := store.(PartStore).GetPart(testCtx(t), key, -1, 2); err == nil {
		t.Error("a part before the beginning was accepted")
	}
	_, err := store.(PartStore).GetPart(testCtx(t), "srv/none", 0, 2)
	wantKind(t, err, KindNotFound)
}

func TestS3Parts(t *testing.T) {
	f := newFakeS3()
	testParts(t, testS3(t, f, 5<<20)) // this one sends the whole object

	// One that answers the asked part.
	ranged := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.Header.Get("Range") != "" {
			whole := httptest.NewRecorder()
			f.ServeHTTP(whole, r)
			if whole.Code == http.StatusOK {
				http.ServeContent(w, r, "", time.Time{}, strings.NewReader(whole.Body.String()))
				return
			}
		}
		f.ServeHTTP(w, r)
	}))
	defer ranged.Close()
	store, err := NewS3(S3Config{Endpoint: ranged.URL, Region: "eu-central-1", Bucket: "bucket", Prefix: "/backups/", AccessKeyID: "AKIDTEST",
		SecretAccessKey: "very-secret-value-123", RetryDelay: time.Millisecond, allowHTTP: true})
	if err != nil {
		t.Fatal(err)
	}
	testParts(t, store)
}

func TestSFTPPartsAndEmptyFolders(t *testing.T) {
	srv := startFakeSFTP(t, true)
	store, err := DialSFTP(testCtx(t), srv.config())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	testParts(t, store)
	const mailbox = "srv/mail-00000000/a.test-d1/box-a-m1"
	folder := store.(PartStore)
	if err := folder.RemoveFolder(testCtx(t), mailbox); err != nil {
		t.Fatal(err)
	}
	if got := readPart(t, store, mailbox+"/data/ab/object", 0, 2); got != "01" {
		t.Fatal("a folder that is not empty was removed")
	}
	if err := store.Delete(testCtx(t), mailbox+"/data/ab/object"); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second time nothing is there
		if err := folder.RemoveFolder(testCtx(t), mailbox); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(srv.local("/backups/" + mailbox)); !os.IsNotExist(err) {
		t.Fatalf("the empty folder is still there: %v", err)
	}
	if _, err := os.Stat(srv.local("/backups/srv/mail-00000000/a.test-d1")); err != nil {
		t.Fatal("the domain's folder was removed too")
	}
	if err := folder.RemoveFolder(testCtx(t), "../outside"); err == nil {
		t.Fatal("a folder outside was accepted")
	}
}

func TestMailFolder(t *testing.T) {
	folder := func(server, id, domain, local string, n int) string {
		t.Helper()
		got, err := MailFolder(server, id, domain, 7, local, 31, n)
		if err != nil {
			t.Fatal(err)
		}
		if !validKey(got) {
			t.Fatalf("%q is no key", got)
		}
		return got
	}
	if got := folder("panel.example", "0a1b2c3d", "Shop.Example", "Info+Sales/../x", 1); got != "panel.example/mail-0a1b2c3d/shop.example-d7/box-info_sales_.._x-m31" {
		t.Fatalf("folder %s", got)
	}
	if got := folder("panel.example", "0a1b2c3d", "shop.example", strings.Repeat("a", 200), 3); !strings.HasSuffix(got, "/box-"+strings.Repeat("a", 64)+"-m31-3") {
		t.Fatalf("folder %s", got)
	}
	for _, bad := range [][3]string{{"", "0a1b2c3d", "a.example"}, {"srv", "../../../", "a.example"}, {"srv", "0a1b2c3d", "../a"}} {
		if got, err := MailFolder(bad[0], bad[1], bad[2], 7, "info", 31, 1); err == nil {
			t.Errorf("accepted %v: %s", bad, got)
		}
	}
}
