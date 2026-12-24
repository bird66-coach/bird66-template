package core

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
)

// The brand images: a logo and a backdrop.
//
// An upload is decoded whole and written again from its pixels, so nothing but pixels is
// kept: no location, no device, no comment, nothing after the image's end. What is written
// again is the stored file. It is made once, on the upload, and never again: the bytes an
// encoder gives depend on the release that wrote them, and a second writing would change a
// hash that a revision's identifier rests on.

// KindBrandImage is a BrandImage.
const KindBrandImage Kind = "brand_image"

// The two slots an image fills.
const (
	SlotLogo     = "logo"
	SlotBackdrop = "backdrop"
)

// BrandImage is one slot's stored bytes, a PNG or a JPEG.
type BrandImage struct {
	Slot  string
	Bytes []byte
}

// ImageLimits are what a slot takes: the size of the file, both as sent and as stored, and
// the longer side in pixels.
type ImageLimits struct {
	Bytes int
	Side  int
}

var imageLimits = map[string]ImageLimits{
	SlotLogo:     {Bytes: 262144, Side: 1024},
	SlotBackdrop: {Bytes: 1048576, Side: 2560},
}

// LimitsOf returns a slot's limits, and whether there is such a slot.
func LimitsOf(slot string) (ImageLimits, bool) {
	l, ok := imageLimits[slot]
	return l, ok
}

// The two formats a brand image may be in, as the image package names them.
const (
	formatPNG  = "png"
	formatJPEG = "jpeg"
)

// jpegQuality is what a JPEG is written again at.
const jpegQuality = 90

// decodeImage reads an image within a slot's limits. The size is read from the header
// before anything is decoded, so a small file cannot make the instance hold a huge picture.
// The format is held by name to the two, whatever decoders the binary happens to link.
func decodeImage(limits ImageLimits, body []byte) (image.Image, string, error) {
	if len(body) > limits.Bytes {
		return nil, "", FaultImageTooLarge
	}
	header, format, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil || (format != formatPNG && format != formatJPEG) || header.Width < 1 || header.Height < 1 {
		return nil, "", FaultNotAnImage
	}
	if header.Width > limits.Side || header.Height > limits.Side {
		return nil, "", FaultImageTooWide
	}
	img, decoded, err := image.Decode(bytes.NewReader(body))
	if err != nil || decoded != format {
		return nil, "", FaultNotAnImage
	}
	return img, format, nil
}

// RewriteImage holds an upload to its slot's limits and returns the image to store, written
// again from the decoded pixels alone. What it returns is within the same byte limit.
func RewriteImage(slot string, upload []byte) (BrandImage, error) {
	limits, ok := imageLimits[slot]
	if !ok {
		return BrandImage{}, fmt.Errorf("%w: no image slot %q", ErrKindValue, slot)
	}
	img, format, err := decodeImage(limits, upload)
	if err != nil {
		return BrandImage{}, err
	}
	var out bytes.Buffer
	if format == formatPNG {
		err = png.Encode(&out, img)
	} else {
		err = jpeg.Encode(&out, img, &jpeg.Options{Quality: jpegQuality})
	}
	if err != nil {
		return BrandImage{}, FaultNotAnImage
	}
	if out.Len() > limits.Bytes {
		return BrandImage{}, FaultImageStoredTooLarge
	}
	return BrandImage{Slot: slot, Bytes: out.Bytes()}, nil
}

// checkBrandImage holds stored bytes to their slot's limits. There is no text in an image
// for the lexicon to read, so it returns an error or nothing, and never a finding.
func checkBrandImage(_ *CompiledLexicon, _ Scope, _ Profile, value any) ([]Finding, error) {
	b, ok := value.(BrandImage)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a brand image", ErrKindValue, value)
	}
	limits, ok := imageLimits[b.Slot]
	if !ok {
		return nil, fmt.Errorf("%w: no image slot %q", ErrKindValue, b.Slot)
	}
	if _, _, err := decodeImage(limits, b.Bytes); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrKindValue, err)
	}
	return nil, nil
}

// canonicalBrandImage returns the stored bytes as they are.
func canonicalBrandImage(value any) ([]byte, error) {
	b, ok := value.(BrandImage)
	if !ok {
		return nil, fmt.Errorf("%w: %T is not a brand image", ErrKindValue, value)
	}
	return b.Bytes, nil
}

// readBrandImage takes the stored bytes as they are: the kind's check decodes them.
func readBrandImage(p ContentPath, body []byte) (any, error) {
	return BrandImage{Slot: p.Slot, Bytes: body}, nil
}
