package dto

type PaperGradeTaskVO struct {
	ID           int64               `json:"id"`
	PaperID      int64               `json:"paperId"`
	PaperCode    string              `json:"paperCode"`
	PaperTitle   string              `json:"paperTitle"`
	Status       string              `json:"status"`
	GradeID      int64               `json:"gradeId"`
	ImageCount   int                 `json:"imageCount"`
	ErrorMessage string              `json:"errorMessage"`
	CreatedAt    string              `json:"createdAt"`
	StartedAt    string              `json:"startedAt,omitempty"`
	FinishedAt   string              `json:"finishedAt,omitempty"`
	Images       []PaperGradeImageVO `json:"images,omitempty"`
}

type PaperGradeTaskPageVO struct {
	List        []PaperGradeTaskVO `json:"list"`
	Total       int64              `json:"total"`
	ActiveCount int64              `json:"activeCount"`
	Page        int                `json:"page"`
	PageSize    int                `json:"pageSize"`
}
