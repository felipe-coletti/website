package images

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Ref is what the database stores (JSONB column): the base key in storage, the format and the
// generated widths. Each variant lives at "<key>-<width>.<ext>", e.g. works/3f9c1a2b-960.jpg.
type Ref struct {
	Key    string `json:"key"`
	Ext    string `json:"ext"`
	Widths []int  `json:"widths"`
}

// Image is what the API gives the client, ready for <img src srcset>.
type Image struct {
	Src    string `json:"src"`
	Srcset string `json:"srcset"`
}

// Width used in the default src (cards); the browser picks another one through srcset when needed
const defaultWidth = 960

// VariantKey is the storage key of the variant with the given width.
func (r Ref) VariantKey(width int) string {
	return fmt.Sprintf("%s-%d.%s", r.Key, width, r.Ext)
}

// Image builds the public URLs from the images domain (IMAGES_URL, e.g. https://img.felipecoletti.com).
// Without that domain the URLs can't be built, so the image is left out.
func (r *Ref) Image(baseURL string) *Image {
	baseURL = strings.TrimRight(baseURL, "/")

	if r == nil || len(r.Widths) == 0 || baseURL == "" {
		return nil
	}

	src := r.Widths[0]
	srcset := make([]string, len(r.Widths))

	for i, width := range r.Widths {
		if width <= defaultWidth {
			src = width
		}

		srcset[i] = baseURL + "/" + r.VariantKey(width) + " " + strconv.Itoa(width) + "w"
	}

	return &Image{
		Src:    baseURL + "/" + r.VariantKey(src),
		Srcset: strings.Join(srcset, ", "),
	}
}

// LargestURL is used in og:image, which has no srcset
func (r *Ref) LargestURL(baseURL string) string {
	baseURL = strings.TrimRight(baseURL, "/")

	if r == nil || len(r.Widths) == 0 || baseURL == "" {
		return ""
	}

	return baseURL + "/" + r.VariantKey(r.Widths[len(r.Widths)-1])
}

// Value stores the reference as JSON in the JSONB column
func (r Ref) Value() (driver.Value, error) {
	data, err := json.Marshal(r)
	return string(data), err
}
