package dto

type CreateWrongBookRequest struct {
	Name            string `json:"name" binding:"required"`
	Description     string `json:"description"`
	ReminderEnabled bool   `json:"reminderEnabled"`
	ReminderDays    []int  `json:"reminderDays"`
	EmailEnabled    bool   `json:"emailEnabled"`
	ReminderEmail   string `json:"reminderEmail"`
}

type UpdateWrongBookRequest struct {
	Name            string `json:"name" binding:"required"`
	Description     string `json:"description"`
	ReminderEnabled bool   `json:"reminderEnabled"`
	ReminderDays    []int  `json:"reminderDays"`
	EmailEnabled    bool   `json:"emailEnabled"`
	ReminderEmail   string `json:"reminderEmail"`
}

type WrongBookVO struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	IsDefault       bool   `json:"isDefault"`
	IsImportDefault bool   `json:"isImportDefault"`
	ReminderEnabled bool   `json:"reminderEnabled"`
	ReminderDays    []int  `json:"reminderDays"`
	EmailEnabled    bool   `json:"emailEnabled"`
	ReminderEmail   string `json:"reminderEmail"`
	ItemCount       int64  `json:"itemCount"`
	DueCount        int64  `json:"dueCount"`
	MasteredCount   int64  `json:"masteredCount"`
}

type SetDefaultImportWrongBookRequest struct {
	BookID int64 `json:"bookId" binding:"required"`
}

type AddWrongBookQuestionRequest struct {
	BankID     int64 `json:"bankId" binding:"required"`
	QuestionID int64 `json:"questionId" binding:"required"`
}

type UpdateWrongBookItemRequest struct {
	Title            string   `json:"title" binding:"required"`
	Type             string   `json:"type" binding:"required"`
	Chapter          string   `json:"chapter"`
	Options          []string `json:"options"`
	Answer           string   `json:"answer"`
	Analysis         string   `json:"analysis"`
	UseOriginalImage bool     `json:"useOriginalImage"`
}

type ReviewWrongBookItemRequest struct {
	Correct bool `json:"correct"`
}

type MoveWrongBookItemRequest struct {
	TargetBookID int64 `json:"targetBookId" binding:"required"`
}

type ExportCustomWrongBookPDFRequest struct {
	IncludeAnswerSheet bool `json:"includeAnswerSheet"`
	DueOnly            bool `json:"dueOnly"`
}

type WrongBookItemVO struct {
	ID                int64    `json:"id"`
	WrongBookID       int64    `json:"wrongBookId"`
	BankID            *int64   `json:"bankId"`
	QuestionID        *int64   `json:"questionId"`
	BankName          string   `json:"bankName"`
	SourceType        string   `json:"sourceType"`
	Title             string   `json:"title"`
	Type              string   `json:"type"`
	Chapter           string   `json:"chapter"`
	Options           []string `json:"options"`
	Answer            string   `json:"answer"`
	Analysis          string   `json:"analysis"`
	ImageURLs         []string `json:"imageUrls"`
	HasOriginalImages bool     `json:"hasOriginalImages"`
	UseOriginalImage  bool     `json:"useOriginalImage"`
	ReviewStage       int      `json:"reviewStage"`
	NextReviewAt      string   `json:"nextReviewAt"`
	LastReviewedAt    string   `json:"lastReviewedAt"`
	LastResult        *bool    `json:"lastResult"`
	Mastered          bool     `json:"mastered"`
	ReminderDue       bool     `json:"reminderDue"`
	ReminderPending   bool     `json:"reminderPending"`
}

type WrongBookAIMessageVO struct {
	ID        int64    `json:"id"`
	Role      string   `json:"role"`
	Content   string   `json:"content"`
	ImageURLs []string `json:"imageUrls"`
	CreatedAt string   `json:"createdAt"`
}

type WrongBookAIAddVO struct {
	Reply        string            `json:"reply"`
	CreatedItems []WrongBookItemVO `json:"createdItems"`
}
