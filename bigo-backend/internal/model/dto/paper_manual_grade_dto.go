package dto

// Manual verdicts deliberately use *bool: an omitted verdict is not "wrong".
type ManualPaperVerdictRequest struct {
	QuestionID int64 `json:"questionId" binding:"required,gt=0"`
	Correct    *bool `json:"correct" binding:"required"`
}

type ManualPaperGradeRequest struct {
	BaseGradeID int64                       `json:"baseGradeId" binding:"gte=0"`
	RequestKey  string                      `json:"requestKey" binding:"required,max=64"`
	Items       []ManualPaperVerdictRequest `json:"items" binding:"required,min=1,max=1000,dive"`
}

type ManualPaperQuestionVO struct {
	BankQuestionVO
	Index    int     `json:"index"`
	MaxScore float64 `json:"maxScore"`
	Correct  *bool   `json:"correct"`
}

type ManualPaperGradeFormVO struct {
	PaperID             int64                   `json:"paperId"`
	BaseGradeID         int64                   `json:"baseGradeId"`
	HasConfiguredScores bool                    `json:"hasConfiguredScores"`
	TotalScore          float64                 `json:"totalScore"`
	Questions           []ManualPaperQuestionVO `json:"questions"`
}
