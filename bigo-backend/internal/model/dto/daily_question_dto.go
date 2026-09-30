package dto

type SaveDailyQuestionConfigRequest struct {
	Enabled         bool     `json:"enabled"`
	BankIDs         []int64  `json:"bankIds"`
	QuestionTypes   []string `json:"questionTypes"`
	Chapters        []string `json:"chapters"`
	Strategy        string   `json:"strategy"`
	QuestionCount   int      `json:"questionCount"`
	Weekdays        []int    `json:"weekdays"`
	AvoidRepeatDays int      `json:"avoidRepeatDays"`
}

type DailyQuestionConfigVO struct {
	Enabled         bool     `json:"enabled"`
	BankIDs         []int64  `json:"bankIds"`
	QuestionTypes   []string `json:"questionTypes"`
	Chapters        []string `json:"chapters"`
	Strategy        string   `json:"strategy"`
	QuestionCount   int      `json:"questionCount"`
	Weekdays        []int    `json:"weekdays"`
	AvoidRepeatDays int      `json:"avoidRepeatDays"`
	EffectiveDate   string   `json:"effectiveDate"`
}

type DailyQuestionAssignmentVO struct {
	ID                   int64            `json:"id"`
	Date                 string           `json:"date"`
	BankID               int64            `json:"bankId"`
	BankName             string           `json:"bankName"`
	QuestionIDs          []int64          `json:"questionIds"`
	Questions            []BankQuestionVO `json:"questions"`
	Status               string           `json:"status"`
	CompletedQuestionIDs []int64          `json:"completedQuestionIds"`
	TotalCount           int              `json:"totalCount"`
	CompletedCount       int              `json:"completedCount"`
	CreatedAt            string           `json:"createdAt"`
	UpdatedAt            string           `json:"updatedAt"`
}

type DailyQuestionTodayVO struct {
	Configured bool                       `json:"configured"`
	Scheduled  bool                       `json:"scheduled"`
	Config     *DailyQuestionConfigVO     `json:"config"`
	Assignment *DailyQuestionAssignmentVO `json:"assignment"`
}

type DailyQuestionProgressRequest struct {
	QuestionID int64 `json:"questionId" binding:"required"`
}

type DailyQuestionHistoryPageVO struct {
	List     []DailyQuestionAssignmentVO `json:"list"`
	Total    int64                       `json:"total"`
	Page     int                         `json:"page"`
	PageSize int                         `json:"pageSize"`
}
