package support

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------- pictures

func encodePNG(img image.Image) []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func testPNG(w, h int) []byte { return encodePNG(image.NewNRGBA(image.Rect(0, 0, w, h))) }

func testNoise(w, h int) []byte {
	img := image.NewGray(image.Rect(0, 0, w, h))
	rand.New(rand.NewSource(1)).Read(img.Pix)
	return encodePNG(img)
}

// corner is a picture whose top left quarter is red, the rest blue.
func corner(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{0, 0, 255, 255}
			if x < w/2 && y < h/2 {
				c = color.RGBA{255, 0, 0, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func testJPEG(img image.Image) []byte {
	var b bytes.Buffer
	_ = jpeg.Encode(&b, img, nil)
	return b.Bytes()
}

// withExif puts a camera's notes with an orientation and a place into a JPEG.
func withExif(raw []byte, orientation int, order binary.ByteOrder) []byte {
	tiff := []byte("MM\x00\x2a")
	if order == binary.ByteOrder(binary.LittleEndian) {
		tiff = []byte("II\x2a\x00")
	}
	tiff = append(tiff, 0, 0, 0, 0)
	order.PutUint32(tiff[4:], 8)
	ifd := make([]byte, 2+12)
	order.PutUint16(ifd, 1)
	order.PutUint16(ifd[2:], 0x0112)
	order.PutUint16(ifd[4:], 3)
	order.PutUint32(ifd[6:], 1)
	order.PutUint16(ifd[10:], uint16(orientation))
	body := append([]byte("Exif\x00\x00"), append(append(tiff, ifd...), []byte("GPS 41.0082N 28.9784E")...)...)
	seg := []byte{0xff, 0xe1, 0, 0}
	binary.BigEndian.PutUint16(seg[2:], uint16(len(body)+2))
	return append(append(append([]byte{}, raw[:2]...), append(seg, body...)...), raw[2:]...)
}

func pngHeader(w, h uint32, depth, colour, interlace byte) []byte {
	raw := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR")
	raw = binary.BigEndian.AppendUint32(raw, w)
	raw = binary.BigEndian.AppendUint32(raw, h)
	raw = append(raw, depth, colour, 0, 0, interlace)
	return append(binary.BigEndian.AppendUint32(raw, crc32.ChecksumIEEE(raw[12:29])), make([]byte, 64)...)
}

func draw(raw []byte) (cleanPicture, error) { return redraw(raw, time.Now().Add(pictureTime)) }

func TestPicturesAreDrawnAnew(t *testing.T) {
	raw := append(testPNG(20, 10), []byte("<?php system('id');")...)
	p, err := draw(raw)
	if err != nil || p.Type != typePNG || p.Width != 20 || p.Height != 10 || bytes.Contains(p.Data, []byte("php")) {
		t.Fatal(p.Type, p.Width, err)
	}
	photo := append(withExif(testJPEG(corner(64, 32)), 1, binary.BigEndian), []byte("<script>")...)
	if p, err = draw(photo); err != nil || bytes.Contains(p.Data, []byte("GPS")) || bytes.Contains(p.Data, []byte("Exif")) || bytes.Contains(p.Data, []byte("script")) {
		t.Fatal(err, "notes kept")
	}
}

// A telephone's photo is stored the way it was held.
func TestPhotoOrientation(t *testing.T) {
	// Where the stored picture's red top left quarter must be seen, for each orientation.
	places := map[int][2]int{1: {0, 0}, 2: {1, 0}, 3: {1, 1}, 4: {0, 1}, 5: {0, 0}, 6: {1, 0}, 7: {1, 1}, 8: {0, 1}}
	for o, at := range places {
		for _, order := range []binary.ByteOrder{binary.BigEndian, binary.LittleEndian} {
			p, err := draw(withExif(testJPEG(corner(64, 32)), o, order))
			if err != nil {
				t.Fatal(o, err)
			}
			w, h := 64, 32
			if o >= 5 {
				w, h = 32, 64
			}
			img, err := jpeg.Decode(bytes.NewReader(p.Data))
			if err != nil || p.Width != w || p.Height != h || img.Bounds().Dx() != w || img.Bounds().Dy() != h {
				t.Fatalf("%d: %dx%d %v", o, p.Width, p.Height, err)
			}
			for qx := range 2 {
				for qy := range 2 {
					r, _, b, _ := img.At(w/4+qx*w/2, h/4+qy*h/2).RGBA()
					if red := r > b; red != (qx == at[0] && qy == at[1]) {
						t.Errorf("orientation %d: quarter %d,%d red=%v", o, qx, qy, red)
					}
				}
			}
		}
	}
	raw := testJPEG(corner(8, 8))
	for i := range 60 { // broken notes never break the picture
		cut := withExif(raw, 6, binary.BigEndian)
		cut[2+4+i%40] ^= 0xff
		if _, err := draw(cut); err != nil {
			t.Fatal(i, err)
		}
	}
}

func TestHostilePictures(t *testing.T) {
	for name, c := range map[string]struct {
		raw  []byte
		want error
	}{
		"svg":         {[]byte(`<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"/>`), errPictureType},
		"html":        {[]byte("<html>"), errPictureType},
		"gif":         {[]byte("GIF89a\x01\x00\x01\x00"), errPictureType},
		"empty jpeg":  {[]byte("\xff\xd8\xff"), errPictureBroken},
		"png bomb":    {pngHeader(60000, 60000, 8, 2, 0), errPictureSize},
		"png huge":    {pngHeader(0xffffffff, 1, 8, 2, 0), errPictureSize},
		"png 16 bit":  {pngHeader(3500, 3500, 16, 6, 0), errPictureSize},
		"png passes":  {pngHeader(3500, 3500, 8, 6, 1), errPictureSize},
		"png zero":    {pngHeader(0, 10, 8, 2, 0), errPictureBroken},
		"png no data": {pngHeader(10, 10, 8, 2, 0), errPictureBroken},
	} {
		if _, err := draw(c.raw); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
	// The size in the header is what counts, before anything is decoded.
	big := testJPEG(corner(16, 16))
	at := bytes.Index(big, []byte{0xff, 0xc0})
	binary.BigEndian.PutUint16(big[at+5:], 65000)
	binary.BigEndian.PutUint16(big[at+7:], 65000)
	if _, err := draw(big); !errors.Is(err, errPictureSize) {
		t.Error(err)
	}
	progressive := testJPEG(corner(16, 16))
	progressive[at+1] = 0xc2
	binary.BigEndian.PutUint16(progressive[at+5:], 3900)
	binary.BigEndian.PutUint16(progressive[at+7:], 4000)
	if _, err := draw(progressive); !errors.Is(err, errPictureSize) {
		t.Error("progressive:", err)
	}
	good := testJPEG(corner(40, 40))
	for i := range good { // every single changed byte: an error or a picture, never a panic
		bad := bytes.Clone(good)
		bad[i] ^= 0x5a
		_, _ = draw(bad)
		_, _ = draw(bad[:i])
	}
}

// manyScans is a progressive grey picture of w x h pixels whose data is cut into so many scans. Each has only
// a few bytes ("nothing more in these blocks") and yet sends the decoder over every block.
func manyScans(w, h, scans int) []byte {
	seg := func(marker byte, body ...byte) []byte {
		return append(binary.BigEndian.AppendUint16([]byte{0xff, marker}, uint16(len(body)+2)), body...)
	}
	size := binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16([]byte{8}, uint16(h)), uint16(w))
	raw := append([]byte{0xff, 0xd8}, seg(0xdb, append([]byte{0}, bytes.Repeat([]byte{1}, 64)...)...)...)
	raw = append(raw, seg(0xc2, append(size, 1, 1, 0x11, 0)...)...)
	one := append([]byte{1}, make([]byte, 15)...) // a table with one code, the bit 0
	raw = append(raw, seg(0xc4, append(append([]byte{0x00}, one...), 0)...)...)
	raw = append(raw, seg(0xc4, append(append([]byte{0x10}, one...), 0xe0)...)...)
	blocks := (w + 7) / 8 * ((h + 7) / 8)
	raw = append(append(raw, seg(0xda, 1, 1, 0, 0, 0, 0)...), make([]byte, (blocks+7)/8)...)
	var scan []byte
	bits, n := 0, 0
	for left := blocks; left > 0 || n%8 != 0; left -= 1<<15 - 1 {
		code, long := 1<<14-1, 15 // the run of 32767 empty blocks
		if left <= 0 {
			code, long = 1, 1 // filled up with ones
		}
		for b := long - 1; b >= 0; b-- {
			if bits, n = bits<<1|code>>b&1, n+1; n%8 == 0 {
				if scan = append(scan, byte(bits)); byte(bits) == 0xff {
					scan = append(scan, 0)
				}
			}
		}
	}
	for range scans - 1 {
		raw = append(append(raw, seg(0xda, 1, 1, 0, 1, 63, 0)...), scan...)
	}
	return append(raw, 0xff, 0xd9)
}

// A small file with thousands of scans would keep the one decoder busy for minutes: it is refused before
// it is decoded, and a decoder that got it all the same ends when its time is over.
func TestManyScans(t *testing.T) {
	if p, err := draw(manyScans(200, 100, maxScans)); err != nil || p.Width != 200 || p.Height != 100 {
		t.Fatal("an ordinary number of scans:", err)
	}
	if _, err := draw(manyScans(200, 100, maxScans+1)); !errors.Is(err, errPictureBroken) {
		t.Fatal(err)
	}
	raw := manyScans(4000, 4000, 5000)
	start := time.Now()
	if _, err := draw(raw); !errors.Is(err, errPictureBroken) || time.Since(start) > 2*time.Second {
		t.Fatal(err, time.Since(start))
	}
	limit := 500 * time.Millisecond
	start = time.Now()
	_, late, err := decode(&timedReader{file: bytes.NewReader(raw), until: start.Add(limit)}, typeJPEG)
	took := time.Since(start)
	t.Logf("%d bytes, %d scans: refused at once; the decoder on its own ended after %v", len(raw), 5000, took)
	if !late || err == nil || took < limit || took > limit+5*time.Second {
		t.Fatal(late, err, took)
	}
	// Time over before the start: every kind of picture is refused as too much work, nothing hangs.
	for _, raw := range [][]byte{testPNG(5, 5), testJPEG(corner(8, 8))} {
		if _, err := redraw(raw, time.Now()); err == nil {
			t.Fatal("drawn after its time")
		}
	}
}

// The decoder steps over some bytes that stand between the parts of a JPEG. A walk that reads them in
// another way would measure another picture than the one that is decoded: such a file is refused.
func TestOddJPEGs(t *testing.T) {
	good := testJPEG(corner(40, 24))
	at := bytes.Index(good, []byte{0xff, 0xc0})
	scan := bytes.Index(good, []byte{0xff, 0xda})
	put := func(i int, more ...byte) []byte { return append(append(bytes.Clone(good[:i]), more...), good[i:]...) }
	frame := bytes.Clone(good[at : at+19])
	for name, raw := range map[string][]byte{
		"ff 00 before a part":    put(at, 0xff, 0x00),
		"ff 00 with a length":    put(2, append([]byte{0xff, 0x00, 0x00, 0x15}, frame...)...),
		"a restart mark outside": put(at, 0xff, 0xd3),
		"loose bytes":            put(at, 1, 2, 3),
		"a second start":         put(at, 0xff, 0xd8),
		"two frames":             put(scan, frame...),
		"no end":                 good[:len(good)-2],
		"colours changed later":  append(bytes.Clone(good[:len(good)-2]), 0xff, 0xee, 0, 14, 'A', 'd', 'o', 'b', 'e', 0, 0, 0, 0, 0, 0, 0, 0xff, 0xd9),
	} {
		if _, err := draw(raw); !errors.Is(err, errPictureBroken) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := draw(put(at, 0xff, 0xff)); err != nil { // fill bytes are allowed
		t.Error("fill bytes:", err)
	}
	// Red, green and blue instead of brightness and colour: a second picture is made of them.
	rgb := bytes.Clone(good)
	rgb[at+10], rgb[at+13], rgb[at+16] = 'R', 'G', 'B'
	rgb[scan+5], rgb[scan+7], rgb[scan+9] = 'R', 'G', 'B'
	if p, err := draw(rgb); err != nil || p.Width != 40 {
		t.Error("RGB:", err)
	}
	binary.BigEndian.PutUint16(rgb[at+5:], 3900)
	binary.BigEndian.PutUint16(rgb[at+7:], 4000)
	rgb[at+11] = 0x11 // no smaller colour parts: 3 bytes and 4 more for a pixel
	if _, err := draw(rgb); !errors.Is(err, errPictureSize) {
		t.Error("large RGB:", err)
	}
}

func TestPicturesOfAReport(t *testing.T) {
	r := newRig(t, func(c *Config) { c.PicturesPerHour = 12; c.PerAddressPerHour = 50; c.MaxBody = 8 << 20 })
	number, _ := r.received(good(), [][]byte{testPNG(10, 10), testJPEG(corner(20, 10))})
	files, _ := os.ReadDir(filepath.Join(r.cfg.DataDir, "reports", number))
	if len(files) != 3 {
		t.Fatal(files)
	}
	for _, f := range files {
		if f.Name() != reportFile && !picturePlace.MatchString(f.Name()) {
			t.Fatalf("name %q", f.Name())
		}
	}
	wantNot(t, r.everything(), "evil", ".php")
	expect(t, r.send(good(), [][]byte{testPNG(1, 1), testPNG(1, 1), testPNG(1, 1), testPNG(1, 1)}), 400, "refused", "too_many_pictures", "pictures")
	a := expect(t, r.send(good(), [][]byte{testPNG(1, 1), []byte("<svg/>")}), 400, "refused", "picture_type", "pictures")
	want(t, a.Text, "PNG")
	a = expect(t, r.send(good(), [][]byte{testPNG(1, 1), pngHeader(9000, 9000, 8, 2, 0)}), 400, "refused", "picture_pixels", "pictures")
	want(t, a.Text, "Picture 2")
	expect(t, r.send(good(), [][]byte{append(testPNG(1, 1), make([]byte, maxPictureFile)...)}), 400, "refused", "picture_large", "pictures")
	for range 6 {
		r.send(good(), [][]byte{[]byte("x")})
	}
	expect(t, r.send(good(), [][]byte{testPNG(1, 1)}), 429, "refused", "too_many", "")
	if len(r.reports()) != 1 {
		t.Fatal("a refused form was stored")
	}
}

// ---------------------------------------------------------------- secrets

// Secrets are put together here so that no scanner takes this file for one that holds them.
func TestSecretsAreFound(t *testing.T) {
	hex64 := strings.Repeat("0123456789abcdef", 4)
	for line, kind := range map[string]string{
		"-----BEGIN OPENSSH " + "PRIVATE KEY-----":          secretPrivateKey,
		"-----BEGIN RSA " + "PRIVATE KEY-----":              secretPrivateKey,
		"key CPK-" + hex64:                                  secretLicence,
		"CPK-" + hex64[:20] + "...":                         secretLicence,
		`"activation_token": "` + hex64 + `"`:               secretLicence,
		"password=hunter2":                                  secretPassword,
		"DB_PASSWORD = 'abc'":                               secretPassword,
		"mysql --password=abc":                              secretPassword,
		"Password: Kx7!pqrs":                                secretPassword,
		"şifre: Elma2026":                                   secretPassword,
		"ŞİFRE=elma":                                        secretPassword,
		"parola = elma":                                     secretPassword,
		"api_key=abcdef":                                    secretPassword,
		"postgres://app:geheim@db/x":                        secretPassword,
		"Authorization: Bearer " + hex64[:24]:               secretToken,
		"ghp" + "_" + strings.Repeat("a1B2", 9):             secretToken,
		"sk" + "_live_" + strings.Repeat("a1B2", 6):         secretToken,
		"$2y$10$" + strings.Repeat("abcdefghij", 5) + "abc": secretToken,
		"$6$salt1234$" + strings.Repeat("abcdefghij", 5):    secretToken,
	} {
		if got := secretKind(line); got != kind {
			t.Errorf("%q: %q, want %q", line, got, kind)
		}
	}
	for _, line := range []string{
		"Password: wrong", "password: incorrect", "The password is not accepted", "I forgot my password.", "Şifre: yanlış", "Parola yanlış",
		"password=***", "password=<hidden>", "PASSWORD=$PASSWORD", "password: ********", "token expired", "Error: token: invalid",
		"see https://example.test/a@b", "CP-2026-79", "CPK-", "secret: hidden", "license key missing", "sha256:abc", "Public key: ok",
		"token = none", "the secret: Administrator-only", "password:", "http://127.0.0.1:1923/login",
	} {
		if got := secretKind(line); got != "" {
			t.Errorf("%q taken for %q", line, got)
		}
	}
}

func TestSecretIsNotStoredAndNamed(t *testing.T) {
	r := newRig(t, nil)
	pass := "Kx7" + "pq9z"
	text := "\r\nfirst line\r\nDB_PASSWORD=" + pass + "\r\nlast"
	a := expect(t, r.send(good("screen", text), nil), 400, "refused", "secret", "screen")
	want(t, a.Text, "Line 3", "What did the screen say?")
	for _, field := range []string{"what", "before", "version"} {
		expect(t, r.send(good(field, "password="+pass), nil), 400, "refused", "secret", field)
	}
	// Without scripts: the same page again, everything kept, the line named, in Turkish.
	rec := r.plain(good("lang", "tr", "t", "nojs", "screen", text), nil, header("Accept", "text/html"))
	page := rec.Body.String()
	want(t, page, "3. satırında", "DB_PASSWORD="+pass, "The mail page stays empty", "Mail, then Add", "ayse@example.test", `value="ubuntu2604" selected`, `lang="tr"`)
	if m := regexp.MustCompile(`(?s)id="f-screen"[^>]*aria-invalid="true"[^>]*>(\n)(\n)first`).FindString(page); m == "" {
		t.Fatal("the field is not marked, or lost its first line")
	}
	if len(r.reports()) != 0 {
		t.Fatal("stored")
	}
	_, key := r.received(good(), nil)
	if rec := r.status("en", key, "do", "message", "message", "it is password="+pass); rec.Code != 400 || !strings.Contains(rec.Body.String(), "Line 1") {
		t.Fatal(rec.Code)
	}
	wantNot(t, r.everything()+r.log.String(), pass)
}

// ---------------------------------------------------------------- the store

func TestNumbersAreNeverReused(t *testing.T) {
	r := newRig(t, nil)
	one, key := r.received(good(), nil)
	if one != "R-2026-0001" {
		t.Fatal(one)
	}
	r.status("en", key, "do", "delete")
	r.restart()
	two, _ := r.received(good("what", "second"), nil)
	if two != "R-2026-0002" {
		t.Fatal(two)
	}
	r.srv.store.beforeRename = nil
	if err := os.WriteFile(filepath.Join(r.cfg.DataDir, "numbers.json"), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	r.restart()
	if three, _ := r.received(good("what", "third"), nil); three != "R-2026-1003" {
		t.Fatal(three)
	}
	r.clk.add(30 * 24 * time.Hour)
	if four, _ := r.received(good("what", "fourth"), nil); four != "R-2027-0001" {
		t.Fatal(four)
	}
}

func TestStoreSurvivesFailures(t *testing.T) {
	r := newRig(t, nil)
	first, _ := r.received(good(), [][]byte{testPNG(3, 3)})
	r.srv.store.beforeRename = func() error { return os.ErrPermission }
	expect(t, r.send(good("what", "disk full"), [][]byte{testPNG(3, 3)}), 503, "not_received", "server", "")
	r.srv.store.beforeRename = nil
	if left, _ := filepath.Glob(filepath.Join(r.cfg.DataDir, "reports", ".tmp-*")); len(r.reports()) != 1 || len(left) != 0 {
		t.Fatal(r.reports(), left)
	}
	// Left over from a power cut, a damaged report, a foreign file: none hides the good one.
	dir := filepath.Join(r.cfg.DataDir, "reports")
	_ = os.MkdirAll(filepath.Join(dir, ".tmp-x"), 0o700)
	_ = os.WriteFile(filepath.Join(dir, ".tmp-x", "a.png"), []byte("x"), 0o600)
	_ = os.MkdirAll(filepath.Join(dir, "R-2026-0007"), 0o700)
	_ = os.WriteFile(filepath.Join(dir, "R-2026-0007", reportFile), []byte("{"), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o600)
	r.restart()
	if _, err := os.Stat(filepath.Join(dir, ".tmp-x")); !os.IsNotExist(err) {
		t.Fatal("left over folder is still there")
	}
	r.signIn()
	want(t, r.desk("/desk").Body.String(), first, "R-2026-0007", "cannot be read")
	if next, _ := r.received(good("what", "next"), nil); next != "R-2026-0008" {
		t.Fatal(next)
	}
	// A picture's name in a changed record cannot lead anywhere else.
	rec := r.record(first)
	data, _ := encodeReport(rec)
	data = bytes.Replace(data, []byte(rec.Pictures[0].File), []byte("../../form.key"), 1)
	_ = os.WriteFile(filepath.Join(dir, first, reportFile), data, 0o600)
	r.restart()
	r.signIn()
	if rec := r.desk("/desk/r/" + first + "/picture/0"); rec.Code == 200 {
		t.Fatal("read a file outside")
	}
}

func TestDeletionByTime(t *testing.T) {
	r := newRig(t, nil)
	open, _ := r.received(good(), nil)
	closed, closedKey := r.received(good("what", "closed"), [][]byte{testPNG(3, 3)})
	held := expect(t, r.plain(good("t", "nojs", "what", "held"), nil), 200, "received", "", "").Number
	r.signIn()
	r.act("/desk/r/"+closed+"/save", "state", "not-defect", "reply", "as designed")
	has := func(n string) bool { _, err := os.Stat(filepath.Join(r.cfg.DataDir, "reports", n)); return err == nil }
	after := func(d time.Duration, o, c, h bool) {
		t.Helper()
		r.clk.add(d)
		r.pass()
		if has(open) != o || has(closed) != c || has(held) != h {
			t.Fatalf("open %v closed %v held %v", has(open), has(closed), has(held))
		}
	}
	day := 24 * time.Hour
	after(89*day, true, true, true)
	after(2*day, true, true, false)
	after(273*day, true, true, false)
	after(2*day, true, false, false)
	if rec := r.status("en", closedKey); rec.Code != 404 {
		t.Fatal(rec.Code)
	}
}

func TestDeletedByReporter(t *testing.T) {
	r := newRig(t, nil)
	number, key := r.received(good(), [][]byte{testPNG(3, 3)})
	want(t, r.status("en", key, "do", "ask").Body.String(), "Delete message "+number)
	if len(r.reports()) != 1 {
		t.Fatal("deleted before it was confirmed")
	}
	want(t, r.status("tr", key, "do", "delete").Body.String(), "Mesajınız silindi")
	if len(r.reports()) != 0 || r.status("en", key).Code != 404 {
		t.Fatal("still there")
	}
	wantNot(t, r.everything(), "mail page", "ayse")
}

func TestMessages(t *testing.T) {
	r := newRig(t, func(c *Config) { c.MessagesPerReport = 3; c.MessagesPerHour = 4 })
	number, key := r.received(good(), nil)
	r.signIn()
	r.desk("/desk/r/" + number)
	wantNot(t, r.desk("/desk").Body.String(), `class="unread"`)
	want(t, r.status("en", key, "do", "message", "message", "It also happens on Friday.").Body.String(), "It also happens on Friday.")
	r.status("en", key, "do", "message", "message", "It also happens on Friday.") // sent twice
	if n := len(r.record(number).Messages); n != 1 {
		t.Fatal(n)
	}
	want(t, r.desk("/desk").Body.String(), `class="unread"`)
	for text, code := range map[string]int{"": 400, strings.Repeat("x", 4001): 400} {
		if rec := r.status("en", key, "do", "message", "message", text); rec.Code != code {
			t.Fatal(rec.Code)
		}
	}
	r.status("en", key, "do", "message", "message", "two")
	r.status("en", key, "do", "message", "message", "three")
	if rec := r.status("en", key, "do", "message", "message", "four"); rec.Code != 429 {
		t.Fatal(rec.Code)
	}
	_, other := r.received(good("what", "another"), nil)
	r.status("en", other, "do", "message", "message", "m1")
	if rec := r.status("en", other, "do", "message", "message", "m2"); rec.Code != 429 || !strings.Contains(rec.Body.String(), "m2</textarea>") {
		t.Fatal(rec.Code, "or the text is lost")
	}
}

func TestSettings(t *testing.T) {
	env := map[string]string{"PORT": "5000"}
	c, err := Load(func(k string) string { return env[k] })
	if err != nil || c.Listen != "127.0.0.1:5000" || c.mailOK() || len(c.DeskProblems) != 1 || c.MaxBody != 1<<20 || c.Address != "" {
		t.Fatal(err, c)
	}
	for k, v := range map[string]string{"SUPPORT_ADDRESS": "https://Support.example.test/", "SMTP_USER": mailbox, "SMTP_PASSWORD": "x", "SMTP_TLS_NAME": "mail.example.test",
		"SUPPORT_TO": operator, "DESK_PASSWORD": "1234567", "DESK_LANGUAGE": "TR", "KEEP_CLOSED_DAYS": "30", "KEEP_SUSPICIOUS_DAYS": "10", "DATA_LIMIT_MB": "500", "REQUEST_LIMIT_KB": "4096"} {
		env[k] = v
	}
	c, err = Load(func(k string) string { return env[k] })
	if err != nil || !c.noticesOK() || len(c.DeskProblems)+len(c.OtherProblems) != 0 || c.Address != "https://support.example.test" ||
		c.DeskLanguage != "tr" || c.KeepClosedDays != 30 || c.KeepHeldDays != 10 || c.DataLimit != 500<<20 || c.MaxBody != 4<<20 {
		t.Fatal(err, c)
	}
	for k, v := range map[string]string{"SUPPORT_ADDRESS": "http://support.example.test", "SUPPORT_TO": "a@b", "DESK_PASSWORD": "123456", "KEEP_CLOSED_DAYS": "0", "REQUEST_LIMIT_KB": "9"} {
		bad := map[string]string{}
		for a, b := range env {
			bad[a] = b
		}
		bad[k] = v
		c, err := Load(func(k string) string { return bad[k] })
		if err != nil || len(c.NoticeProblems)+len(c.DeskProblems)+len(c.OtherProblems) != 1 {
			t.Errorf("%s=%s: %v %+v", k, v, err, c)
		}
	}
	// Where to listen and to answer must be right, or the program does not start.
	for want, env := range map[string]map[string]string{
		"missing=PORT":            {},
		"invalid=PORT":            {"PORT": "70000"},
		"invalid=SUPPORT_SOCKET":  {"SUPPORT_SOCKET": "support.sock"},
		"invalid=SUPPORT_PATH":    {"PORT": "1", "SUPPORT_PATH": "/support", "SUPPORT_PATH_TR": "/tr/destek/"},
		"invalid=SUPPORT_PATH_TR": {"PORT": "1", "SUPPORT_PATH": "/support/"},
	} {
		if _, err := Load(func(k string) string { return env[k] }); err == nil || err.Error() != want {
			t.Errorf("%v, want %s", err, want)
		}
	}
	for _, tr := range []string{"/support/", "/support/tr/", "//", "/", "/a/../b/", "/a b/", "https://x/", "/Destek/"} {
		env := map[string]string{"PORT": "1", "SUPPORT_PATH": "/support/", "SUPPORT_PATH_TR": tr}
		if _, err := Load(func(k string) string { return env[k] }); err == nil {
			t.Errorf("Turkish address %q taken", tr)
		}
	}
	// Missing settings close only their own part.
	r := newRig(t, func(c *Config) {
		c.DeskProblems = []string{"short=DESK_PASSWORD"}
		c.MailProblems = []string{"missing=SMTP_PASSWORD"}
	})
	r.received(good(), nil)
	r.pass()
	if rec := r.post("/desk/signin", map[string][]string{"password": {testPassword}}); rec.Code != 503 || !strings.Contains(rec.Body.String(), "DESK_PASSWORD") {
		t.Fatal(rec.Code)
	}
	want(t, r.log.String(), "outcome=setting short=DESK_PASSWORD", "outcome=setting missing=SMTP_PASSWORD")
}

func TestWorkIsAsLargeAsConfigured(t *testing.T) {
	var c Config
	defaultLimits(&c)
	_, nonce := newTicket(make([]byte, 32), time.Now())
	work := solveWork(nonce, c.WorkParts, c.WorkBits)
	if checkWork(nonce, work, c.WorkParts, c.WorkBits) != nil || checkWork(nonce, work, c.WorkParts, 40) == nil || c.WorkParts*(1<<c.WorkBits) < 100000 {
		t.Fatal("work")
	}
}
