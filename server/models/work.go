package models

import (
	"time"
	"website-backend/images"
)

// Work is a portfolio work; it is public once IsPublished is set and PublishedAt has passed.
// CoverRef is what the database stores; Cover is built from it by ResolveCover.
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

// ResolveCover builds the cover URLs from the reference stored in the database
func (w *Work) ResolveCover(imagesURL string) {
	w.Cover = w.CoverRef.Image(imagesURL)
}
