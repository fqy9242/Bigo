package dto

type CreateBankRequest struct {
	Name        string   `json:"name" binding:"required"`
	Description string   `json:"description"`
	CoverURL    string   `json:"coverUrl"`
	Tags        []string `json:"tags"`
}

type BankVO struct {
	ID           int64    `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	CoverURL     string   `json:"coverUrl"`
	Progress     int      `json:"progress"`
	StudiedCount int      `json:"studiedCount"`
	TotalCount   int      `json:"totalCount"`
	Favorite     bool     `json:"favorite"`
	NeedReview   bool     `json:"needReview"`
	Tags         []string `json:"tags"`
	UpdatedAt    string   `json:"updatedAt"`
}

type BankDetailVO struct {
	BankVO
	Questions []BankQuestionVO `json:"questions"`
}

type PracticeOverviewVO struct {
	TotalQuestions int              `json:"totalQuestions"`
	StudiedCount   int              `json:"studiedCount"`
	CorrectCount   int              `json:"correctCount"`
	WrongCount     int              `json:"wrongCount"`
	AccuracyRate   float64          `json:"accuracyRate"`
	RecentQuestions []BankQuestionVO `json:"recentQuestions"`
}

type CreateQuestionRequest struct {
	Title       string `json:"title" binding:"required"`
	Type        string `json:"type" binding:"required"`
	Chapter     string `json:"chapter"`
	Options     string `json:"options"`
	Analysis    string `json:"analysis"`
	Answer      string `json:"answer"`
}

type BankQuestionVO struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Type      string `json:"type"`
	Chapter   string `json:"chapter"`
	Options   string `json:"options"`
	Analysis  string `json:"analysis"`
	Answer    string `json:"answer"`
	Completed bool   `json:"completed"`
	Correct   *bool  `json:"correct"`
}

type SubmitQuestionRequest struct {
	UserAnswer string `json:"userAnswer"`
}

type SubmitQuestionResultVO struct {
	Correct       bool   `json:"correct"`
	CorrectAnswer string `json:"correctAnswer"`
	Analysis      string `json:"analysis"`
}

type QuestionImportResultVO struct {
	SuccessCount int `json:"successCount"`
	FailCount    int `json:"failCount"`
}
