package models

import (
	"time"
	"website-backend/images"
)

type Work struct {
	ID          uint          `json:"id"`
	Title       string        `json:"title"`
	Slug        string        `json:"slug"`
	Content     string        `json:"content"`
	IsPublished bool          `json:"isPublished"`
	CreatedAt   time.Time     `json:"createdAt"`
	PublishedAt *time.Time    `json:"publishedAt"`
	CoverRef    *images.Ref   `json:"-"`
	Tags        []Tag         `json:"tags"`
	Cover       *images.Image `json:"cover"`
}

// ResolveCover monta as URLs da capa a partir da referência salva no banco
func (w *Work) ResolveCover(imagesURL string) {
	w.Cover = w.CoverRef.Image(imagesURL)
}
