package images

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"

	_ "image/gif"
)

// Widths generated for each image (never wider than the original)
var variantWidths = []int{480, 960, 1600}

const (
	maxPixels   = 40_000_000
	jpegQuality = 82
)

// ErrTooLarge is returned for images above the pixel limit, read from the header before the full decode.
var ErrTooLarge = errors.New("image is too large")

// Variant is one resized copy of an image, ready to be stored under Key.
type Variant struct {
	Key         string
	Data        []byte
	ContentType string
}

// Process decodes the uploaded image (JPEG, PNG or GIF) and generates the resized variants.
// The name comes from a hash of the content, so the same image always gets the same keys and the
// URLs can be cached forever. JPEG for photos; PNG when the image has transparency.
func Process(data []byte, prefix string) (Ref, []Variant, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return Ref{}, nil, err
	}

	if config.Width*config.Height > maxPixels {
		return Ref{}, nil, ErrTooLarge
	}

	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Ref{}, nil, err
	}

	hash := sha256.Sum256(data)
	ref := Ref{Key: prefix + "/" + hex.EncodeToString(hash[:8]), Ext: "jpg"}
	contentType := "image/jpeg"

	if !isOpaque(decoded) {
		ref.Ext = "png"
		contentType = "image/png"
	}

	// RGBA (premultiplied alpha): averaging pixels doesn't darken transparent edges
	bounds := decoded.Bounds()
	source := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(source, source.Bounds(), decoded, bounds.Min, draw.Src)

	var variants []Variant

	for _, width := range widthsFor(bounds.Dx()) {
		height := max(1, bounds.Dy()*width/bounds.Dx())
		resized := resize(source, width, height)

		var buf bytes.Buffer

		if ref.Ext == "png" {
			err = png.Encode(&buf, resized)
		} else {
			err = jpeg.Encode(&buf, resized, &jpeg.Options{Quality: jpegQuality})
		}

		if err != nil {
			return Ref{}, nil, err
		}

		ref.Widths = append(ref.Widths, width)
		variants = append(variants, Variant{Key: ref.VariantKey(width), Data: buf.Bytes(), ContentType: contentType})
	}

	return ref, variants, nil
}

// Standard widths narrower than the original, plus the original itself (capped at the largest standard one)
func widthsFor(sourceWidth int) []int {
	var widths []int

	for _, width := range variantWidths {
		if width < sourceWidth {
			widths = append(widths, width)
		}
	}

	largest := min(sourceWidth, variantWidths[len(variantWidths)-1])

	if len(widths) == 0 || widths[len(widths)-1] != largest {
		widths = append(widths, largest)
	}

	return widths
}

func isOpaque(img image.Image) bool {
	if o, ok := img.(interface{ Opaque() bool }); ok {
		return o.Opaque()
	}

	return true
}
