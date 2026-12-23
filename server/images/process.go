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

// Larguras geradas para cada imagem (nunca maiores que a original)
var variantWidths = []int{480, 960, 1600}

const (
	maxPixels   = 40_000_000
	jpegQuality = 82
)

var ErrTooLarge = errors.New("image is too large")

type Variant struct {
	Key         string
	Data        []byte
	ContentType string
}

// Process decodifica a imagem enviada (JPEG, PNG ou GIF) e gera as variantes redimensionadas.
// O nome vem do hash do conteúdo, então a mesma imagem sempre gera as mesmas chaves e as URLs
// podem ter cache eterno. JPEG para fotos; PNG quando a imagem tem transparência.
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

	// RGBA (alfa pré-multiplicado): a média dos pixels não escurece as bordas transparentes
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

// Larguras padrão menores que a original, mais a própria original (limitada à maior padrão)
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
