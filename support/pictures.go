package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"time"
)

// A visitor's picture is hostile until it was taken apart: it is recognised by its content, its size is
// known before anything is decoded, and what is stored is a new picture drawn from the pixels alone.
// Descriptions, places, thumbnails and anything put behind the picture stay out. One picture is decoded
// at a time in the whole program (Server.decoding), within pictureMemory.

const (
	maxPictures    = 3
	maxPictureFile = 5 << 20    // a file as it is sent
	maxStoredFile  = 8 << 20    // the redrawn one
	maxPixels      = 30_000_000 // a 24 megapixel telephone photo fits
	pictureMemory  = 160 << 20  // what decoding one picture may take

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

// redraw checks a file and draws it anew. The caller holds the decoding slot.
func redraw(raw []byte) (cleanPicture, error) {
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
	if int64(p.Width)*int64(p.Height) > maxPixels || memory > pictureMemory {
		return p, errPictureSize
	}
	var img image.Image
	var err error
	if p.Type == typePNG {
		img, err = png.Decode(bytes.NewReader(raw))
	} else {
		img, err = jpeg.Decode(bytes.NewReader(raw))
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
	out := &boundedBuffer{max: maxStoredFile}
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
	p.Data = out.buf.Bytes()
	return p, nil
}

type boundedBuffer struct {
	buf  bytes.Buffer
	max  int
	full bool
}

func (b *boundedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > b.max {
		b.full = true
		return 0, io.ErrShortWrite
	}
	return b.buf.Write(p)
}

// pngCost reads the size from the first chunk (IHDR) and says what decoding takes at most.
func pngCost(raw []byte) (w, h int, memory int64) {
	if len(raw) < 33 || string(raw[12:16]) != "IHDR" {
		return 0, 0, 0
	}
	width, height := binary.BigEndian.Uint32(raw[16:]), binary.BigEndian.Uint32(raw[20:])
	if width == 0 || height == 0 || width > maxPixels || height > maxPixels {
		if width == 0 || height == 0 {
			return 0, 0, 0
		}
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

// jpegCost reads the size from the frame header. A progressive picture keeps all its coefficients in
// memory (four bytes for each) beside the pixels.
func jpegCost(raw []byte) (w, h int, memory int64) {
	for i := 2; i+4 <= len(raw); {
		if raw[i] != 0xff {
			return 0, 0, 0
		}
		marker := raw[i+1]
		if marker == 0xff { // fill byte
			i++
			continue
		}
		if marker == 0x01 || marker >= 0xd0 && marker <= 0xd8 { // no length
			i += 2
			continue
		}
		size := int(binary.BigEndian.Uint16(raw[i+2:]))
		if size < 2 || i+2+size > len(raw) {
			return 0, 0, 0
		}
		body := raw[i+4 : i+2+size]
		if marker == 0xda || marker == 0xd9 { // the picture's data, or its end, before any frame header
			return 0, 0, 0
		}
		if marker >= 0xc0 && marker <= 0xcf && marker != 0xc4 && marker != 0xc8 && marker != 0xcc {
			if len(body) < 6 {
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
			if marker == 0xc2 {
				memory += samples * 4
			}
			if parts == 4 {
				memory += int64(width) * int64(height) * 4
			}
			return width, height, memory
		}
		i += 2 + size
	}
	return 0, 0, 0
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

// redrawAll redraws a report's pictures, one after the other and one in the whole program at a time.
// at is the first picture that cannot be used, counted from 1.
func (s *Server) redrawAll(raw [][]byte) (out []cleanPicture, at int, err error) {
	for i, file := range raw {
		select {
		case s.decoding <- struct{}{}:
		case <-time.After(s.cfg.SlotWait):
			return nil, 0, errBusy
		}
		p, err := redraw(file)
		<-s.decoding
		if err != nil {
			return nil, i + 1, err
		}
		out = append(out, p)
	}
	return out, 0, nil
}
