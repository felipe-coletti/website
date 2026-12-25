package models

import "time"

// Post is a blog post; it is public once IsPublished is set and PublishedAt has passed.
type Post struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Slug        string     `json:"slug"`
	Content     string     `json:"content"`
	IsPublished bool       `json:"isPublished"`
	CreatedAt   time.Time  `json:"createdAt"`
	PublishedAt *time.Time `json:"publishedAt"`
	Tags        []Tag      `json:"tags"`
}
