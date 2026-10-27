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

type QuestionSearchItemVO struct {
	BankQuestionVO
	BankID       int64  `json:"bankId"`
	BankName     string `json:"bankName"`
	SubjectName  string `json:"subjectName"`
	CategoryName string `json:"categoryName"`
}

type QuestionSearchPageVO struct {
	Records []QuestionSearchItemVO `json:"records"`
	Current int                    `json:"current"`
	Size    int                    `json:"size"`
	Total   int64                  `json:"total"`
	Keyword string                 `json:"keyword"`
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
	GradingMethod     string `json:"gradingMethod"`
	ManualCorrect     *bool  `json:"manualCorrect"`
}

type SubmitQuestionResultVO struct {
	QuestionID     int64                   `json:"questionId"`
	Completed      bool                    `json:"completed"`
	Correct        bool                    `json:"correct"`
	SelectedOption string                  `json:"selectedOption"`
	CorrectAnswer  string                  `json:"correctAnswer"`
	Analysis       string                  `json:"analysis"`
	AIScore        *int                    `json:"aiScore,omitempty"`
	AIFeedback     string                  `json:"aiFeedback,omitempty"`
	GradingMethod  string                  `json:"gradingMethod"`
	InWrongBook    bool                    `json:"inWrongBook"`
	Record         *QuestionAnswerRecordVO `json:"record,omitempty"`
}

type QuestionAnswerRecordVO struct {
	ID              int64  `json:"id"`
	QuestionID      int64  `json:"questionId"`
	UserAnswer      string `json:"userAnswer"`
	Correct         bool   `json:"correct"`
	CorrectAnswer   string `json:"correctAnswer"`
	AIScore         *int   `json:"aiScore,omitempty"`
	AIFeedback      string `json:"aiFeedback,omitempty"`
	GradingMethod   string `json:"gradingMethod,omitempty"`
	DurationSeconds int    `json:"durationSeconds"`
	AnsweredAt      string `json:"answeredAt"`
}

type WrongBookStatusVO struct {
	QuestionID     int64                   `json:"questionId"`
	InWrongBook    bool                    `json:"inWrongBook"`
	WrongBookID    int64                   `json:"wrongBookId"`
	WrongBookName  string                  `json:"wrongBookName"`
	Completed      bool                    `json:"completed"`
	Correct        bool                    `json:"correct"`
	SelectedOption string                  `json:"selectedOption"`
	CorrectAnswer  string                  `json:"correctAnswer"`
	Record         *QuestionAnswerRecordVO `json:"record,omitempty"`
}

type QuestionImportResultVO struct {
	DetectedCount  int      `json:"detectedCount"`
	ImportedCount  int      `json:"importedCount"`
	FailedCount    int      `json:"failedCount"`
	FailureReasons []string `json:"failureReasons"`
}

type AIQuestionImageRegionVO struct {
	ImageIndex int `json:"imageIndex"`
	X          int `json:"x"`
	Y          int `json:"y"`
	Width      int `json:"width"`
	Height     int `json:"height"`
}

type AIQuestionDraftVO struct {
	TempID           string                    `json:"tempId"`
	Title            string                    `json:"title"`
	Type             string                    `json:"type"`
	Chapter          string                    `json:"chapter"`
	Options          []string                  `json:"options"`
	Answer           string                    `json:"answer"`
	Analysis         string                    `json:"analysis"`
	SubQuestions     []OpenSubQuestionVO       `json:"subQuestions"`
	UseOriginalImage *bool                     `json:"useOriginalImage,omitempty"`
	ImageRegions     []AIQuestionImageRegionVO `json:"imageRegions,omitempty"`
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

type ExportWrongBookPDFRequest struct {
	IncludeAnswerSheet bool `json:"includeAnswerSheet"`
}

type PaperQuestionScoreRequest struct {
	QuestionID int64   `json:"questionId"`
	Score      float64 `json:"score"`
}

type PaperGradeSummaryVO struct {
	GradeID     int64   `json:"gradeId"`
	EarnedScore float64 `json:"earnedScore"`
	TotalScore  float64 `json:"totalScore"`
	Percentage  float64 `json:"percentage"`
	GradedAt    string  `json:"gradedAt"`
}

type PaperExamVO struct {
	ID                  int64                `json:"id"`
	PaperCode           string               `json:"paperCode"`
	BankID              int64                `json:"bankId"`
	SourceType          string               `json:"sourceType"`
	SourceID            int64                `json:"sourceId"`
	Title               string               `json:"title"`
	QuestionCount       int                  `json:"questionCount"`
	TotalScore          float64              `json:"totalScore"`
	HasConfiguredScores bool                 `json:"hasConfiguredScores"`
	GradeCount          int                  `json:"gradeCount"`
	CreatedAt           string               `json:"createdAt"`
	LatestGrade         *PaperGradeSummaryVO `json:"latestGrade,omitempty"`
}

type PaperExamPageVO struct {
	List         []PaperExamVO `json:"list"`
	Total        int64         `json:"total"`
	PendingCount int64         `json:"pendingCount"`
	GradedCount  int64         `json:"gradedCount"`
	Page         int           `json:"page"`
	PageSize     int           `json:"pageSize"`
}

type PaperLocatorVO struct {
	Paper      PaperExamVO `json:"paper"`
	BankID     int64       `json:"bankId"`
	SourceType string      `json:"sourceType"`
	SourceID   int64       `json:"sourceId"`
}

type PaperGradeQuestionVO struct {
	QuestionID       int64                  `json:"questionId"`
	Index            int                    `json:"index"`
	Type             string                 `json:"type"`
	Title            string                 `json:"title"`
	RecognizedAnswer string                 `json:"recognizedAnswer"`
	CorrectAnswer    string                 `json:"correctAnswer"`
	AwardedScore     float64                `json:"awardedScore"`
	MaxScore         float64                `json:"maxScore"`
	Correct          bool                   `json:"correct"`
	Confidence       int                    `json:"confidence"`
	Feedback         string                 `json:"feedback"`
	AppliedRules     []AppliedGradingRuleVO `json:"appliedRules"`
}

type PaperGradeResultVO struct {
	GradeID             int64                  `json:"gradeId"`
	GradingMethod       string                 `json:"gradingMethod,omitempty"`
	PaperID             int64                  `json:"paperId"`
	PaperCode           string                 `json:"paperCode"`
	ScoringMode         string                 `json:"scoringMode"`
	HasConfiguredScores bool                   `json:"hasConfiguredScores"`
	EarnedScore         float64                `json:"earnedScore"`
	TotalScore          float64                `json:"totalScore"`
	Percentage          float64                `json:"percentage"`
	Summary             string                 `json:"summary"`
	Items               []PaperGradeQuestionVO `json:"items"`
	GradedAt            string                 `json:"gradedAt"`
}

type PaperGradeImageVO struct {
	ID           int64  `json:"id"`
	PageIndex    int    `json:"pageIndex"`
	OriginalName string `json:"originalName"`
	ContentType  string `json:"contentType"`
	SizeBytes    int64  `json:"sizeBytes"`
}

type PaperGradeRecordVO struct {
	GradeID       int64   `json:"gradeId"`
	GradingMethod string  `json:"gradingMethod,omitempty"`
	PaperID       int64   `json:"paperId"`
	PaperCode     string  `json:"paperCode"`
	PaperTitle    string  `json:"paperTitle"`
	BankID        int64   `json:"bankId"`
	SourceType    string  `json:"sourceType"`
	SourceID      int64   `json:"sourceId"`
	EarnedScore   float64 `json:"earnedScore"`
	TotalScore    float64 `json:"totalScore"`
	Percentage    float64 `json:"percentage"`
	Summary       string  `json:"summary"`
	ImageCount    int     `json:"imageCount"`
	QuestionCount int     `json:"questionCount"`
	GradedAt      string  `json:"gradedAt"`
}

type PaperGradeHistoryPageVO struct {
	List     []PaperGradeRecordVO `json:"list"`
	Total    int64                `json:"total"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"pageSize"`
}

type PaperGradeDetailVO struct {
	PaperGradeResultVO
	PaperTitle string              `json:"paperTitle"`
	BankID     int64               `json:"bankId"`
	SourceType string              `json:"sourceType"`
	SourceID   int64               `json:"sourceId"`
	Images     []PaperGradeImageVO `json:"images"`
}

type PaperRegradeRequest struct {
	ConfirmExternalAI bool `json:"confirmExternalAI"`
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
