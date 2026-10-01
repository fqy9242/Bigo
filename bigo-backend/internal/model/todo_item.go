package model

import "time"

const (
	TodoPriorityLow    = "low"
	TodoPriorityMedium = "medium"
	TodoPriorityHigh   = "high"

	TodoStatusPending   = "pending"
	TodoStatusCompleted = "completed"
	TodoStatusCancelled = "cancelled"
)

// TodoItem is a user-owned task with an optional one-shot email reminder.
// ReminderClaimedAt acts as a short delivery lease so multiple application
// instances cannot send the same reminder concurrently.
type TodoItem struct {
	BaseEntity
	ID                    int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID                int64      `gorm:"column:user_id;not null;index:idx_todo_user_status_due,priority:1" json:"userId"`
	Title                 string     `gorm:"column:title;type:varchar(200);not null" json:"title"`
	Description           string     `gorm:"column:description;type:text;not null" json:"description"`
	DueAt                 *time.Time `gorm:"column:due_at;index:idx_todo_user_status_due,priority:3" json:"dueAt"`
	Priority              string     `gorm:"column:priority;type:varchar(16);not null;default:'medium'" json:"priority"`
	Status                string     `gorm:"column:status;type:varchar(16);not null;default:'pending';index:idx_todo_user_status_due,priority:2;index:idx_todo_reminder_scan,priority:1" json:"status"`
	ReminderEnabled       bool       `gorm:"column:reminder_enabled;not null;default:false;index:idx_todo_reminder_scan,priority:2" json:"reminderEnabled"`
	ReminderAt            *time.Time `gorm:"column:reminder_at;index:idx_todo_reminder_scan,priority:3" json:"reminderAt"`
	ReminderEmail         string     `gorm:"column:reminder_email;type:varchar(254);not null;default:''" json:"reminderEmail"`
	ReminderSentAt        *time.Time `gorm:"column:reminder_sent_at;index:idx_todo_reminder_scan,priority:4" json:"remindedAt"`
	ReminderClaimedAt     *time.Time `gorm:"column:reminder_claimed_at" json:"-"`
	ReminderLastAttemptAt *time.Time `gorm:"column:reminder_last_attempt_at" json:"-"`
	ReminderAttemptCount  int        `gorm:"column:reminder_attempt_count;not null;default:0" json:"-"`
	ReminderLastError     string     `gorm:"column:reminder_last_error;type:varchar(1000);not null;default:''" json:"-"`
	CompletedAt           *time.Time `gorm:"column:completed_at" json:"completedAt"`
}

func (TodoItem) TableName() string {
	return "todo_item"
}
