package images

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Ref é o que fica salvo no banco (coluna JSONB): a chave base no storage, o formato e as
// larguras geradas. Cada variante fica em "<key>-<largura>.<ext>", ex: works/3f9c1a2b-960.jpg.
type Ref struct {
	Key    string `json:"key"`
	Ext    string `json:"ext"`
	Widths []int  `json:"widths"`
}

// Image é o que a API entrega ao client, pronto para <img src srcset>.
type Image struct {
	Src    string `json:"src"`
	Srcset string `json:"srcset"`
}

// Largura usada no src padrão (cards); o navegador escolhe outra pelo srcset quando precisa
const defaultWidth = 960

func (r Ref) VariantKey(width int) string {
	return fmt.Sprintf("%s-%d.%s", r.Key, width, r.Ext)
}

// Image monta as URLs públicas a partir de IMAGES_URL (ex: https://img.felipecoletti.com).
// Sem IMAGES_URL configurada, não há como montar as URLs e a imagem é omitida.
func (r *Ref) Image() *Image {
	baseURL := strings.TrimRight(os.Getenv("IMAGES_URL"), "/")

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

// LargestURL é usada no og:image, onde não existe srcset
func (r *Ref) LargestURL() string {
	baseURL := strings.TrimRight(os.Getenv("IMAGES_URL"), "/")

	if r == nil || len(r.Widths) == 0 || baseURL == "" {
		return ""
	}

	return baseURL + "/" + r.VariantKey(r.Widths[len(r.Widths)-1])
}

// Value grava a referência como JSON na coluna JSONB
func (r Ref) Value() (driver.Value, error) {
	data, err := json.Marshal(r)
	return string(data), err
}
