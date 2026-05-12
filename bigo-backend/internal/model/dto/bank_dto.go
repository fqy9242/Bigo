package dto

type CreateBankRequest struct {
	Name        string   `json:"name" binding:"required"`
	SubjectID   int64    `json:"subjectId"`
	CategoryID  int64    `json:"categoryId"`
	Description string   `json:"description"`
	CoverURL    string   `json:"coverUrl"`
	Tags        []string `json:"tags"`
}

type UpdateBankRequest struct {
	Name        string   `json:"name" binding:"required"`
	SubjectID   int64    `json:"subjectId"`
	CategoryID  int64    `json:"categoryId"`
	Description string   `json:"description"`
	CoverURL    string   `json:"coverUrl"`
	Tags        []string `json:"tags"`
}

type SubjectVO struct {
	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Categories  []CategoryVO `json:"categories"`
}

type CategoryVO struct {
	ID          int64    `json:"id"`
	SubjectID   int64    `json:"subjectId"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Banks       []BankVO `json:"banks"`
}

type CreateSubjectRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type CreateCategoryRequest struct {
	SubjectID   int64  `json:"subjectId" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type BankVO struct {
	ID           int64    `json:"id"`
	Name         string   `json:"name"`
	SubjectID    int64    `json:"subjectId"`
	SubjectName  string   `json:"subjectName"`
	CategoryID   int64    `json:"categoryId"`
	CategoryName string   `json:"categoryName"`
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
	TotalQuestions  int              `json:"totalQuestions"`
	StudiedCount    int              `json:"studiedCount"`
	CorrectCount    int              `json:"correctCount"`
	WrongCount      int              `json:"wrongCount"`
	AccuracyRate    float64          `json:"accuracyRate"`
	RecentQuestions []BankQuestionVO `json:"recentQuestions"`
}

type CreateQuestionRequest struct {
	Title    string   `json:"title" binding:"required"`
	Type     string   `json:"type" binding:"required"`
	Chapter  string   `json:"chapter"`
	Options  []string `json:"options"`
	Analysis string   `json:"analysis"`
	Answer   string   `json:"answer"`
}

type UpdateQuestionRequest struct {
	Title    string   `json:"title" binding:"required"`
	Type     string   `json:"type" binding:"required"`
	Chapter  string   `json:"chapter"`
	Options  []string `json:"options"`
	Analysis string   `json:"analysis"`
	Answer   string   `json:"answer"`
}

type BankQuestionVO struct {
	ID        int64    `json:"id"`
	Title     string   `json:"title"`
	Type      string   `json:"type"`
	Chapter   string   `json:"chapter"`
	Options   []string `json:"options"`
	Analysis  string   `json:"analysis"`
	Answer    string   `json:"answer"`
	Completed bool     `json:"completed"`
	Correct   *bool    `json:"correct"`
}

type SubmitQuestionRequest struct {
	UserAnswer        string `json:"userAnswer"`
	SelectedOption    string `json:"selectedOption"`
	DurationSeconds   int    `json:"durationSeconds"`
	ClientCorrectFlag *bool  `json:"correct"`
}

type SubmitQuestionResultVO struct {
	Correct       bool   `json:"correct"`
	CorrectAnswer string `json:"correctAnswer"`
	Analysis      string `json:"analysis"`
}

type QuestionImportResultVO struct {
	DetectedCount  int      `json:"detectedCount"`
	ImportedCount  int      `json:"importedCount"`
	FailedCount    int      `json:"failedCount"`
	FailureReasons []string `json:"failureReasons"`
}

type AIQuestionDraftVO struct {
	TempID   string   `json:"tempId"`
	Title    string   `json:"title"`
	Type     string   `json:"type"`
	Chapter  string   `json:"chapter"`
	Options  []string `json:"options"`
	Answer   string   `json:"answer"`
	Analysis string   `json:"analysis"`
}

type AIQuestionParseResultVO struct {
	Questions []AIQuestionDraftVO `json:"questions"`
	RawText   string              `json:"rawText"`
	Warnings  []string            `json:"warnings"`
}

type ConfirmAIQuestionImportRequest struct {
	Questions []AIQuestionDraftVO `json:"questions" binding:"required"`
}
