package dto

type CreateBankRequest struct {
	Name        string   `json:"name" binding:"required"`
	SubjectID   int64    `json:"subjectId"`
	CategoryID  int64    `json:"categoryId"`
	Description string   `json:"description"`
	CoverURL    string   `json:"coverUrl"`
	Tags        []string `json:"tags"`
	IsPublic    bool     `json:"isPublic"`
}

type UpdateBankRequest struct {
	Name        string   `json:"name" binding:"required"`
	SubjectID   int64    `json:"subjectId"`
	CategoryID  int64    `json:"categoryId"`
	Description string   `json:"description"`
	CoverURL    string   `json:"coverUrl"`
	Tags        []string `json:"tags"`
	IsPublic    *bool    `json:"isPublic"`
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

type UpdateCategoryRequest struct {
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
	IsPublic     bool     `json:"isPublic"`
	IsOwner      bool     `json:"isOwner"`
	Tags         []string `json:"tags"`
	UpdatedAt    string   `json:"updatedAt"`
}

type BankDetailVO struct {
	BankVO
	Questions []BankQuestionVO `json:"questions"`
}

type QuestionPageVO struct {
	Records []BankQuestionVO `json:"records"`
	Current int              `json:"current"`
	Size    int              `json:"size"`
	Total   int64            `json:"total"`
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
	Title        string              `json:"title" binding:"required"`
	Type         string              `json:"type" binding:"required"`
	Chapter      string              `json:"chapter"`
	Options      []string            `json:"options"`
	Analysis     string              `json:"analysis"`
	Answer       string              `json:"answer"`
	SubQuestions []OpenSubQuestionVO `json:"subQuestions"`
}

type UpdateQuestionRequest struct {
	Title        string              `json:"title" binding:"required"`
	Type         string              `json:"type" binding:"required"`
	Chapter      string              `json:"chapter"`
	Options      []string            `json:"options"`
	Analysis     string              `json:"analysis"`
	Answer       string              `json:"answer"`
	SubQuestions []OpenSubQuestionVO `json:"subQuestions"`
}

type BankQuestionVO struct {
	ID            int64               `json:"id"`
	Title         string              `json:"title"`
	Type          string              `json:"type"`
	Chapter       string              `json:"chapter"`
	Options       []string            `json:"options"`
	Analysis      string              `json:"analysis"`
	AIExplanation string              `json:"aiExplanation"`
	Answer        string              `json:"answer"`
	SubQuestions  []OpenSubQuestionVO `json:"subQuestions"`
	Completed     bool                `json:"completed"`
	Correct       *bool               `json:"correct"`
	InWrongBook   bool                `json:"inWrongBook"`
	Note          *QuestionNoteVO     `json:"note,omitempty"`
}

type OpenSubQuestionVO struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Answer   string `json:"answer"`
	Analysis string `json:"analysis"`
}

type SubmitQuestionRequest struct {
	UserAnswer        string `json:"userAnswer"`
	SelectedOption    string `json:"selectedOption"`
	DurationSeconds   int    `json:"durationSeconds"`
	ClientCorrectFlag *bool  `json:"correct"`
}

type SubmitQuestionResultVO struct {
	QuestionID     int64  `json:"questionId"`
	Completed      bool   `json:"completed"`
	Correct        bool   `json:"correct"`
	SelectedOption string `json:"selectedOption"`
	CorrectAnswer  string `json:"correctAnswer"`
	Analysis       string `json:"analysis"`
	AIScore        *int   `json:"aiScore,omitempty"`
	AIFeedback     string `json:"aiFeedback,omitempty"`
	InWrongBook    bool   `json:"inWrongBook"`
}

type WrongBookStatusVO struct {
	QuestionID  int64 `json:"questionId"`
	InWrongBook bool  `json:"inWrongBook"`
}

type QuestionImportResultVO struct {
	DetectedCount  int      `json:"detectedCount"`
	ImportedCount  int      `json:"importedCount"`
	FailedCount    int      `json:"failedCount"`
	FailureReasons []string `json:"failureReasons"`
}

type AIQuestionDraftVO struct {
	TempID       string              `json:"tempId"`
	Title        string              `json:"title"`
	Type         string              `json:"type"`
	Chapter      string              `json:"chapter"`
	Options      []string            `json:"options"`
	Answer       string              `json:"answer"`
	Analysis     string              `json:"analysis"`
	SubQuestions []OpenSubQuestionVO `json:"subQuestions"`
}

type AIQuestionParseResultVO struct {
	Questions []AIQuestionDraftVO `json:"questions"`
	RawText   string              `json:"rawText"`
	Warnings  []string            `json:"warnings"`
}

type ConfirmAIQuestionImportRequest struct {
	Questions []AIQuestionDraftVO `json:"questions" binding:"required"`
}

type ExportPaperPDFRequest struct {
	QuestionIDs          []int64                     `json:"questionIds" binding:"required"`
	IncludeAnswerSheet   bool                        `json:"includeAnswerSheet"`
	IncludeInlineAnswers bool                        `json:"includeInlineAnswers"`
	TypeScores           map[string]float64          `json:"typeScores"`
	QuestionScores       []PaperQuestionScoreRequest `json:"questionScores"`
}

type PaperQuestionScoreRequest struct {
	QuestionID int64   `json:"questionId"`
	Score      float64 `json:"score"`
}

type QuestionAIExplanationVO struct {
	QuestionID int64  `json:"questionId"`
	Content    string `json:"content"`
	Cached     bool   `json:"cached"`
}

type FillMissingAnswersRequest struct {
	ConfirmExternalAI bool `json:"confirmExternalAI"`
	Limit             int  `json:"limit"`
}

type FillMissingAnswersResultVO struct {
	MissingCount   int64    `json:"missingCount"`
	ProcessedCount int      `json:"processedCount"`
	FilledCount    int      `json:"filledCount"`
	FailedCount    int      `json:"failedCount"`
	RemainingCount int64    `json:"remainingCount"`
	FailureReasons []string `json:"failureReasons"`
}

type SaveQuestionNoteRequest struct {
	Content string `json:"content"`
}

type QuestionNoteVO struct {
	ID            int64  `json:"id"`
	BankID        int64  `json:"bankId"`
	QuestionID    int64  `json:"questionId"`
	QuestionTitle string `json:"questionTitle"`
	QuestionType  string `json:"questionType"`
	Chapter       string `json:"chapter"`
	Content       string `json:"content"`
	UpdatedAt     string `json:"updatedAt"`
}
