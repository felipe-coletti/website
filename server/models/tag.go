package models

// Tag groups posts and works; Slug identifies it in URLs.
type Tag struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}
