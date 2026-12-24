package core

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math/rand"
	"testing"
)

func picture(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.Set(x, y, color.RGBA{uint8(x * 7), uint8(y * 5), 90, 255})
		}
	}
	return img
}

func pngOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, picture(w, h)); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func jpegOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, picture(w, h), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// chunk is one PNG chunk.
func chunk(name string, data []byte) []byte {
	out := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
	body := append([]byte(name), data...)
	return binary.BigEndian.AppendUint32(append(out, body...), crc32.ChecksumIEEE(body))
}

const pngHeader = 8 + 4 + 4 + 13 + 4 // the signature and the IHDR chunk

func TestBrandImagesAreDecodedAndWrittenAgain(t *testing.T) {
	const secret = "taken at 51.5N 0.1W"

	plain := pngOf(t, 8, 6)
	withText := append(append(append([]byte{}, plain[:pngHeader]...), chunk("tEXt", []byte("Comment\x00"+secret))...), plain[pngHeader:]...)
	withText = append(withText, []byte("trailing "+secret)...)
	photo := jpegOf(t, 8, 6)
	segment := append([]byte{0xff, 0xe1, 0, 0}, []byte("Exif\x00\x00"+secret)...)
	binary.BigEndian.PutUint16(segment[2:], uint16(len(segment)-2))
	withExif := append(append(append([]byte{}, photo[:2]...), segment...), photo[2:]...)

	for _, c := range []struct {
		name, slot, path string
		upload           []byte
	}{
		{"a PNG with a text chunk", SlotLogo, "branding/logo.png", withText},
		{"a JPEG with a metadata segment", SlotBackdrop, "branding/backdrop.jpg", withExif},
	} {
		if !bytes.Contains(c.upload, []byte(secret)) {
			t.Fatalf("%s: the plant is not in the upload", c.name)
		}
		got, err := RewriteImage(c.slot, c.upload)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if bytes.Contains(got.Bytes, []byte("51.5N")) {
			t.Errorf("%s: the metadata is in the stored bytes", c.name)
		}
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(got.Bytes)); err != nil || cfg.Width != 8 || cfg.Height != 6 {
			t.Errorf("%s: stored as %+v, %v", c.name, cfg, err)
		}
		if path, err := ImagePath(got); err != nil || path != c.path {
			t.Errorf("%s: its path is %q, %v; want %q", c.name, path, err, c.path)
		}
		if found, err := checkBrandImage(nil, ScopeOperator, ProfileTeaching, got); err != nil || found != nil {
			t.Errorf("%s: the stored bytes do not pass their own check: %v, %v", c.name, found, err)
		}
	}

	// A GIF decodes here, since this file links its decoder: it is refused by its name.
	var moving bytes.Buffer
	if err := gif.Encode(&moving, picture(4, 4), nil); err != nil {
		t.Fatal(err)
	}
	if _, format, err := image.Decode(bytes.NewReader(moving.Bytes())); err != nil || format != "gif" {
		t.Fatalf("the plant is not a GIF this binary reads: %q, %v", format, err)
	}

	// A PNG that ends after a truecolour header declaring a side over the limit: read in the
	// right order, its size is the answer, and nothing is decoded.
	header := []byte{0, 0, 4, 1, 0, 0, 0, 1, 8, 2, 0, 0, 0} // 1,025 by 1
	wide := append(append([]byte{}, plain[:8]...), chunk("IHDR", header)...)

	// Noise at a low quality is small as sent and large once written again at 90.
	noise := image.NewGray(image.Rect(0, 0, 900, 900))
	rng := rand.New(rand.NewSource(1))
	for i := range noise.Pix {
		noise.Pix[i] = uint8(rng.Intn(256))
	}
	var grows bytes.Buffer
	if err := jpeg.Encode(&grows, noise, &jpeg.Options{Quality: 10}); err != nil {
		t.Fatal(err)
	}
	if grows.Len() > 262144 {
		t.Fatalf("the plant is %d bytes as sent, over the limit itself", grows.Len())
	}

	for _, c := range []struct {
		name, slot string
		upload     []byte
		want       ShapeFault
	}{
		{"a GIF", SlotLogo, moving.Bytes(), FaultNotAnImage},
		{"an SVG", SlotLogo, []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), FaultNotAnImage},
		{"nothing", SlotLogo, nil, FaultNotAnImage},
		{"a PNG cut short", SlotLogo, plain[:len(plain)-20], FaultNotAnImage},
		{"a side over the limit", SlotLogo, wide, FaultImageTooWide},
		{"a logo over its limit", SlotLogo, make([]byte, 262145), FaultImageTooLarge},
		{"a backdrop over its limit", SlotBackdrop, make([]byte, 1048577), FaultImageTooLarge},
		{"an upload that grows", SlotLogo, grows.Bytes(), FaultImageStoredTooLarge},
	} {
		if got, err := RewriteImage(c.slot, c.upload); err != c.want || got.Bytes != nil {
			t.Errorf("%s: %v, want %v", c.name, err, c.want)
		}
	}
	// The same upload fits the other slot, whose limits are wider.
	if _, err := RewriteImage(SlotBackdrop, grows.Bytes()); err != nil {
		t.Errorf("the backdrop's own limit: %v", err)
	}
	if _, err := RewriteImage("icon", plain); err == nil {
		t.Error("an unknown slot was given an image")
	}
	for name, bad := range map[string]BrandImage{
		"stored bytes that are no image": {Slot: SlotLogo, Bytes: []byte("x")},
		"an unknown slot":                {Slot: "icon", Bytes: plain},
	} {
		if _, err := checkBrandImage(nil, ScopeOperator, ProfileTeaching, bad); err == nil {
			t.Errorf("%s passed the kind's check", name)
		}
	}
}
