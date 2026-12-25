package models

import "time"

// SiteContent is a piece of site text identified by Key, such as the home page's welcome text.
type SiteContent struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updatedAt"`
}
