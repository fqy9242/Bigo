package dto

type SaveTodoRequest struct {
	Title           string `json:"title" binding:"required"`
	Description     string `json:"description"`
	DueAt           string `json:"dueAt"`
	Priority        string `json:"priority"`
	ReminderEnabled bool   `json:"reminderEnabled"`
	ReminderAt      string `json:"reminderAt"`
	ReminderEmail   string `json:"reminderEmail"`
}

type UpdateTodoStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type TodoVO struct {
	ID              int64   `json:"id"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	DueAt           *string `json:"dueAt"`
	Priority        string  `json:"priority"`
	Status          string  `json:"status"`
	ReminderEnabled bool    `json:"reminderEnabled"`
	ReminderAt      *string `json:"reminderAt"`
	ReminderEmail   string  `json:"reminderEmail"`
	RemindedAt      *string `json:"remindedAt"`
	CompletedAt     *string `json:"completedAt"`
	CreatedAt       string  `json:"createdAt"`
	UpdatedAt       string  `json:"updatedAt"`
}
