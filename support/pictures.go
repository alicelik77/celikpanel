package support

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"runtime/debug"
	"time"
)

// A visitor's picture is hostile until it was taken apart: it is recognised by its content, its size and
// the work it makes are known before anything is decoded, and what is stored is a new picture drawn from
// the pixels alone. Descriptions, places, thumbnails and anything put behind the picture stay out. The
// pictures of one report are decoded at a time in the whole program (Server.decoding), one after the
// other, within pictureMemory and within a time for each and for all.

const (
	maxPictures    = 3
	maxPictureFile = 5 << 20    // a file as it is sent
	maxStoredFile  = 6 << 20    // the redrawn one
	maxPixels      = 16_000_000 // the form's page makes larger ones smaller before it sends them
	pictureMemory  = 88 << 20   // what decoding one picture may take: a 12 megapixel progressive photo fits
	maxScans       = 20         // parts of a JPEG's data; cameras and browsers write 1 to 10
	pictureTime    = 10 * time.Second
	picturesTime   = 20 * time.Second // all pictures of one report

	typePNG  = "image/png"
	typeJPEG = "image/jpeg"
)

var (
	errPictureType   = errors.New("not a PNG or JPEG picture")
	errPictureSize   = errors.New("too many pixels")
	errPictureBroken = errors.New("the picture cannot be read")
	errPictureLarge  = errors.New("the picture takes too much room")
)

// cleanPicture is what is kept of a sent file.
type cleanPicture struct {
	Type          string
	Width, Height int
	Data          []byte
}

func (p cleanPicture) extension() string {
	if p.Type == typePNG {
		return ".png"
	}
	return ".jpg"
}

func pictureType(raw []byte) string {
	switch {
	case bytes.HasPrefix(raw, []byte("\x89PNG\r\n\x1a\n")):
		return typePNG
	case bytes.HasPrefix(raw, []byte("\xff\xd8\xff")):
		return typeJPEG
	}
	return ""
}

// timedReader gives a file out in small pieces and fails once the time is over. A decoder cannot be
// stopped from outside, but none of them goes on without its file.
type timedReader struct {
	file  *bytes.Reader
	until time.Time
	late  bool
}

func (t *timedReader) Read(p []byte) (int, error) {
	if !time.Now().Before(t.until) {
		t.late = true
		return 0, errPictureLarge
	}
	return t.file.Read(p[:min(len(p), 64)])
}

// redraw checks a file and draws it anew until the given time. The caller holds the decoding slot.
func redraw(raw []byte, until time.Time) (cleanPicture, error) {
	p := cleanPicture{Type: pictureType(raw)}
	var memory int64
	switch p.Type {
	case typePNG:
		p.Width, p.Height, memory = pngCost(raw)
	case typeJPEG:
		p.Width, p.Height, memory = jpegCost(raw)
	default:
		return p, errPictureType
	}
	if p.Width <= 0 || p.Height <= 0 {
		return p, errPictureBroken
	}
	pixels := int64(p.Width) * int64(p.Height)
	if pixels > maxPixels {
		return p, errPictureSize
	}
	// The decoder must see the very picture that was measured here.
	file := func() *timedReader { return &timedReader{file: bytes.NewReader(raw), until: until} }
	seen, format, err := image.DecodeConfig(bufio.NewReader(file()))
	if err != nil || seen.Width != p.Width || seen.Height != p.Height || "image/"+format != p.Type {
		return p, errPictureBroken
	}
	if p.Type == typeJPEG && (seen.ColorModel == color.RGBAModel || seen.ColorModel == color.CMYKModel) {
		memory += pixels * 4 // put together into a second picture
	}
	if memory > pictureMemory {
		return p, errPictureSize
	}
	img, late, err := decode(file(), p.Type)
	if late {
		return p, errPictureLarge
	}
	if err != nil || img.Bounds().Dx() != p.Width || img.Bounds().Dy() != p.Height {
		return p, errPictureBroken
	}
	if p.Type == typeJPEG { // the note "hold it this way up" goes with the other notes: turn the picture itself
		if o := jpegOrientation(raw); o > 1 {
			img = turned{Image: img, how: o, w: p.Width, h: p.Height}
			p.Width, p.Height = img.Bounds().Dx(), img.Bounds().Dy()
		}
	}
	out := &boundedBuffer{max: maxStoredFile, until: until}
	if p.Type == typePNG {
		err = png.Encode(out, img)
	} else {
		err = jpeg.Encode(out, img, &jpeg.Options{Quality: 88})
	}
	if err != nil {
		if out.full {
			return p, errPictureLarge
		}
		return p, errPictureBroken
	}
	p.Data = bytes.Clone(out.buf.Bytes()) // without the buffer's spare room
	return p, nil
}

func decode(file *timedReader, kind string) (img image.Image, late bool, err error) {
	if kind == typePNG {
		img, err = png.Decode(file)
	} else {
		img, err = jpeg.Decode(file)
	}
	return img, file.late, err
}

// boundedBuffer takes a new picture until it is too large or the time is over.
type boundedBuffer struct {
	buf   bytes.Buffer
	max   int
	until time.Time
	full  bool
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > b.max || !time.Now().Before(b.until) {
		b.full = true
		return 0, io.ErrShortWrite
	}
	return b.buf.Write(p)
}

// pngCost reads the size from the first chunk (IHDR) and says what decoding takes at most.
func pngCost(raw []byte) (w, h int, memory int64) {
	if len(raw) < 33 || string(raw[8:16]) != "\x00\x00\x00\x0dIHDR" {
		return 0, 0, 0
	}
	width, height := binary.BigEndian.Uint32(raw[16:]), binary.BigEndian.Uint32(raw[20:])
	switch {
	case width == 0 || height == 0:
		return 0, 0, 0
	case width > maxPixels || height > maxPixels:
		return maxPixels, maxPixels, 0 // too large, whatever it is
	}
	perPixel := int64(4)
	if raw[24] == 16 {
		perPixel = 8
	}
	if raw[28] != 0 { // interlaced: the passes are drawn first, then put together
		perPixel *= 2
	}
	return int(width), int(height), int64(width) * int64(height) * perPixel
}

// jpegCost walks through the whole file, from one marker to the next: the size from the one frame header,
// the number of scans, the end. Each scan of a progressive picture can cost the work of all its pixels
// for a few bytes, so a file with more than maxScans is refused, as is anything a decoder might read in
// another way than this walk. A progressive picture keeps all its coefficients in memory (four bytes for
// each) beside the pixels. A picture that cannot be used has no size.
func jpegCost(raw []byte) (w, h int, memory int64) {
	scans := 0
	for i := 2; i+1 < len(raw) && raw[i] == 0xff; {
		marker := raw[i+1]
		if marker == 0xff { // fill byte
			i++
			continue
		}
		if marker == 0xd9 && scans > 0 { // the end; what stands behind it is never read
			return w, h, memory
		}
		if marker < 0xc0 || marker >= 0xd0 && marker <= 0xd9 || i+4 > len(raw) { // none of these may stand here
			break
		}
		size := int(binary.BigEndian.Uint16(raw[i+2:]))
		if size < 2 || i+2+size > len(raw) {
			break
		}
		body := raw[i+4 : i+2+size]
		i += 2 + size
		switch {
		case marker == 0xda: // a scan: its data goes to the next marker
			if scans++; w == 0 || scans > maxScans {
				return 0, 0, 0
			}
			for i+1 < len(raw) && (raw[i] != 0xff || raw[i+1] == 0 || raw[i+1] >= 0xd0 && raw[i+1] <= 0xd7) {
				i++
			}
		case marker == 0xee && scans > 0: // the note on the colours, after they were used
			return 0, 0, 0
		case marker <= 0xcf && marker != 0xc4 && marker != 0xc8 && marker != 0xcc: // the frame header
			if w, h, memory = jpegFrame(body, marker == 0xc2, w > 0); w == 0 {
				return 0, 0, 0
			}
		}
	}
	return 0, 0, 0
}

func jpegFrame(body []byte, progressive, second bool) (w, h int, memory int64) {
	if second || len(body) < 6 {
		return 0, 0, 0
	}
	height, width := int(binary.BigEndian.Uint16(body[1:])), int(binary.BigEndian.Uint16(body[3:]))
	parts := int(body[5])
	if width == 0 || height == 0 || parts == 0 || parts > 4 || len(body) < 6+3*parts {
		return 0, 0, 0
	}
	most, sum := 1, 0
	for c := range parts {
		factors := body[7+3*c]
		area := int(factors>>4) * int(factors&15)
		most, sum = max(most, area), sum+area
	}
	samples := int64(width+32) * int64(height+32) * int64(sum) / int64(most) // blocks are filled up to 32
	memory = samples
	if progressive {
		memory += samples * 4
	}
	return width, height, memory
}

// jpegOrientation reads the one value of the camera's notes (EXIF) that changes how a picture looks:
// 1 upright, 2 to 8 turned or mirrored. Anything unclear is 1.
func jpegOrientation(raw []byte) int {
	for i := 2; i+4 <= len(raw) && raw[i] == 0xff; {
		marker := raw[i+1]
		size := int(binary.BigEndian.Uint16(raw[i+2:]))
		if marker == 0xda || marker == 0xff || size < 2 || i+2+size > len(raw) {
			return 1
		}
		if body := raw[i+4 : i+2+size]; marker == 0xe1 && bytes.HasPrefix(body, []byte("Exif\x00\x00")) {
			return tiffOrientation(body[6:])
		}
		i += 2 + size
	}
	return 1
}

func tiffOrientation(b []byte) int {
	if len(b) < 8 {
		return 1
	}
	var order binary.ByteOrder = binary.BigEndian
	switch string(b[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
	default:
		return 1
	}
	at := int64(order.Uint32(b[4:]))
	if at < 8 || at+2 > int64(len(b)) {
		return 1
	}
	entries := int64(order.Uint16(b[at:]))
	for n := range entries {
		e := at + 2 + 12*n
		if e+12 > int64(len(b)) {
			return 1
		}
		if order.Uint16(b[e:]) == 0x0112 && order.Uint16(b[e+2:]) == 3 {
			if o := int(order.Uint16(b[e+8:])); o >= 1 && o <= 8 {
				return o
			}
			return 1
		}
	}
	return 1
}

// turned shows a picture as its orientation says, without a second copy in memory.
type turned struct {
	image.Image
	how, w, h int // w and h of the stored picture
}

func (t turned) Bounds() image.Rectangle {
	if t.how >= 5 {
		return image.Rect(0, 0, t.h, t.w)
	}
	return image.Rect(0, 0, t.w, t.h)
}

func (t turned) At(x, y int) color.Color {
	right, bottom := t.w-1, t.h-1
	switch t.how {
	case 2:
		x = right - x
	case 3:
		x, y = right-x, bottom-y
	case 4:
		y = bottom - y
	case 5:
		x, y = y, x
	case 6:
		x, y = y, bottom-x
	case 7:
		x, y = right-y, bottom-x
	case 8:
		x, y = right-y, x
	}
	return t.Image.At(x, y)
}

// redrawAll redraws a report's pictures, one after the other; one report in the whole program at a time.
// Each sent file is let go of as soon as it is drawn. at is the first picture that cannot be used,
// counted from 1.
func (s *Server) redrawAll(raw [][]byte) (out []cleanPicture, at int, err error) {
	select {
	case s.decoding <- struct{}{}:
		defer func() { <-s.decoding }()
	case <-time.After(s.cfg.SlotWait):
		return nil, 0, errBusy
	}
	end := time.Now().Add(picturesTime)
	for i := range raw {
		until := time.Now().Add(pictureTime)
		if until.After(end) {
			until = end
		}
		p, err := redraw(raw[i], until)
		raw[i] = nil
		if p.Width*p.Height > 1_000_000 {
			debug.FreeOSMemory() // the pixels go back now, not when the next picture needs the room
		}
		if err != nil {
			return nil, i + 1, err
		}
		out = append(out, p)
	}
	return out, 0, nil
}
