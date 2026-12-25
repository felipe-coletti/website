package models

// Contact is a way to reach the author, shown on the contact page in Position order.
type Contact struct {
	ID       uint   `json:"id"`
	Type     string `json:"type"`
	Label    string `json:"label"`
	URL      string `json:"url"`
	Position int    `json:"position"`
}
