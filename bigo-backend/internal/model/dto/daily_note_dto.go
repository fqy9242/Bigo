package dto

type SaveDailyNoteRequest struct {
	NoteDate string `json:"noteDate"`
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content" binding:"required"`
}

type ExportDailyNotePDFRequest struct {
	Email string `json:"email" binding:"required"`
}

type DailyNoteVO struct {
	ID        int64  `json:"id"`
	NoteDate  string `json:"noteDate"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}
