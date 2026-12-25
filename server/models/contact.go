package models

type Contact struct {
	ID       uint   `json:"id"`
	Type     string `json:"type"`
	Label    string `json:"label"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}
