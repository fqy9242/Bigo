package dto

type SaveMemoryCardRequest struct {
	Question       string `json:"question"`
	Answer         string `json:"answer"`
	Topic          string `json:"topic"`
	Intervals      []int  `json:"intervals"`
	RetryDays      int    `json:"retryDays"`
	NextReviewDate string `json:"nextReviewDate"`
	Revision       int64  `json:"revision"`
}

type ReviewMemoryCardRequest struct {
	Revision int64 `json:"revision" binding:"required,gt=0"`
	Mastered *bool `json:"mastered" binding:"required"`
}

type MemoryCardVO struct {
	ID int64 `json:"id"`
	SaveMemoryCardRequest
	AIAnswer       bool   `json:"aiAnswer"`
	Streak         int    `json:"streak"`
	ReviewCount    int    `json:"reviewCount"`
	LastReviewDate string `json:"lastReviewDate"`
	MasteredAfter  int    `json:"masteredAfter"`
}

type MemorySummary struct {
	Today         string `json:"today"`
	Total         int64  `json:"total"`
	Due           int64  `json:"due"`
	ReviewedToday int64  `json:"reviewedToday"`
	NextDate      string `json:"nextDate"`
}

type MemoryCardPage struct {
	Summary MemorySummary  `json:"summary"`
	Matched int64          `json:"matched"`
	Items   []MemoryCardVO `json:"items"`
}
