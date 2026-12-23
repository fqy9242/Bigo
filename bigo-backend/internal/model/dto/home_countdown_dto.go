package dto

type SaveHomeCountdownRequest struct {
	Enabled    *bool    `json:"enabled" binding:"required"`
	Title      string   `json:"title"`
	TargetDate string   `json:"targetDate"`
	Quotes     []string `json:"quotes"`
}

type HomeCountdownVO struct {
	Configured bool     `json:"configured"`
	Enabled    bool     `json:"enabled"`
	Title      string   `json:"title"`
	TargetDate string   `json:"targetDate"`
	Quotes     []string `json:"quotes"`
	TimeZone   string   `json:"timeZone"`
}
