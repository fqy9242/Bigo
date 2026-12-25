package dto

type StudyNodeImage struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type StudyNode struct {
	ID              string          `json:"id"`
	ParentID        string          `json:"parentId"`
	Title           string          `json:"title"`
	Kind            string          `json:"kind"`
	Status          string          `json:"status"`
	Progress        int             `json:"progress"`
	StartDate       string          `json:"startDate"`
	EndDate         string          `json:"endDate"`
	EstimateMinutes int             `json:"estimateMinutes"`
	Notes           string          `json:"notes"`
	Priority        string          `json:"priority"`
	Collapsed       bool            `json:"collapsed"`
	DependsOn       []string        `json:"dependsOn"`
	Color           string          `json:"color"`
	Side            string          `json:"side"`
	OffsetX         int             `json:"offsetX,omitempty"`
	OffsetY         int             `json:"offsetY,omitempty"`
	Link            string          `json:"link"`
	Image           *StudyNodeImage `json:"image,omitempty"`
}

type StudyDocument struct {
	Version      int         `json:"version"`
	Title        string      `json:"title"`
	Kind         string      `json:"kind"`
	StartDate    string      `json:"startDate"`
	EndDate      string      `json:"endDate"`
	DailyMinutes int         `json:"dailyMinutes"`
	RootID       string      `json:"rootId"`
	Nodes        []StudyNode `json:"nodes"`
}

type SaveStudyPlanRequest struct {
	Revision int64         `json:"revision"`
	Document StudyDocument `json:"document" binding:"required"`
}

type StudyPlanVO struct {
	ID        int64          `json:"id"`
	Title     string         `json:"title"`
	Kind      string         `json:"kind"`
	StartDate string         `json:"startDate"`
	EndDate   string         `json:"endDate"`
	Revision  int64          `json:"revision"`
	TaskCount int            `json:"taskCount"`
	DoneCount int            `json:"doneCount"`
	Progress  int            `json:"progress"`
	UpdatedAt string         `json:"updatedAt"`
	Document  *StudyDocument `json:"document,omitempty"`
}

type StudyPlanPage struct {
	Items []StudyPlanVO `json:"items"`
	Total int64         `json:"total"`
}

type StudyImportResult struct {
	Document StudyDocument `json:"document"`
	Warnings []string      `json:"warnings"`
}
