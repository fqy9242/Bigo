package service

import (
	"strings"
	"testing"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

func TestBuildTodoItemNormalizesDefaultsAndShanghaiTimes(t *testing.T) {
	item, err := buildTodoItem(9, dto.SaveTodoRequest{
		Title:       " 复习图论 ",
		Description: " 完成两道题 ",
		DueAt:       "2026-10-02T20:30",
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.UserID != 9 || item.Title != "复习图论" || item.Description != "完成两道题" {
		t.Fatalf("unexpected normalized item: %#v", item)
	}
	if item.Priority != model.TodoPriorityMedium || item.Status != model.TodoStatusPending {
		t.Fatalf("unexpected defaults: %#v", item)
	}
	if item.DueAt == nil || item.DueAt.Format(time.RFC3339) != "2026-10-02T20:30:00+08:00" {
		t.Fatalf("unexpected due time: %v", item.DueAt)
	}
}

func TestBuildTodoItemValidatesReminder(t *testing.T) {
	tests := []struct {
		name    string
		request dto.SaveTodoRequest
		want    string
	}{
		{
			name: "missing reminder time",
			request: dto.SaveTodoRequest{
				Title: "task", ReminderEnabled: true, ReminderEmail: "user@example.com",
			},
			want: "提醒时间",
		},
		{
			name: "invalid reminder email",
			request: dto.SaveTodoRequest{
				Title: "task", ReminderEnabled: true, ReminderAt: "2026-10-02T08:00", ReminderEmail: "invalid",
			},
			want: "有效邮箱",
		},
		{
			name: "reminder after due time",
			request: dto.SaveTodoRequest{
				Title: "task", DueAt: "2026-10-02T08:00", ReminderEnabled: true,
				ReminderAt: "2026-10-02T09:00", ReminderEmail: "user@example.com",
			},
			want: "不能晚于",
		},
		{
			name:    "invalid priority",
			request: dto.SaveTodoRequest{Title: "task", Priority: "urgent"},
			want:    "优先级",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := buildTodoItem(1, test.request)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("expected error containing %q, got %v", test.want, err)
			}
		})
	}
}

func TestParseTodoOptionalTimeAcceptsRFC3339AndDate(t *testing.T) {
	utcValue, err := parseTodoOptionalTime("2026-10-01T12:00:00Z")
	if err != nil {
		t.Fatal(err)
	}
	if got := utcValue.In(todoLocation).Format("2006-01-02 15:04"); got != "2026-10-01 20:00" {
		t.Fatalf("unexpected converted time: %s", got)
	}
	dateValue, err := parseTodoOptionalTime("2026-10-01")
	if err != nil {
		t.Fatal(err)
	}
	if got := dateValue.Format("2006-01-02 15:04:05"); got != "2026-10-01 23:59:59" {
		t.Fatalf("date-only deadline should mean end of day, got %s", got)
	}
}

func TestTodoReminderChangedOnlyResetsDeliveryForScheduleChanges(t *testing.T) {
	reminderAt := time.Date(2026, 10, 2, 8, 0, 0, 0, todoLocation)
	sentAt := reminderAt.Add(-time.Hour)
	current := model.TodoItem{
		ReminderEnabled: true,
		ReminderAt:      &reminderAt,
		ReminderEmail:   "user@example.com",
		ReminderSentAt:  &sentAt,
	}
	contentEdit := current
	contentEdit.Title = "new title"
	if todoReminderChanged(current, contentEdit) {
		t.Fatal("content-only edits must not re-arm an already delivered reminder")
	}

	rescheduled := current
	nextTime := reminderAt.Add(time.Hour)
	rescheduled.ReminderAt = &nextTime
	if !todoReminderChanged(current, rescheduled) {
		t.Fatal("a schedule change must re-arm reminder delivery")
	}
	resetTodoReminderDelivery(&rescheduled)
	if rescheduled.ReminderSentAt != nil || rescheduled.ReminderAttemptCount != 0 || rescheduled.ReminderLastError != "" {
		t.Fatalf("delivery state was not reset: %#v", rescheduled)
	}
}

func TestNextTodoReminderScanUsesShanghaiMinuteBoundary(t *testing.T) {
	now := time.Date(2026, 10, 1, 9, 30, 42, 0, time.UTC)
	next := nextTodoReminderScan(now)
	if got := next.In(todoLocation).Format(time.RFC3339); got != "2026-10-01T17:31:00+08:00" {
		t.Fatalf("unexpected next scan: %s", got)
	}
}

func TestTodoVOUsesNullableRFC3339Times(t *testing.T) {
	createdAt := time.Date(2026, 10, 1, 2, 0, 0, 0, time.UTC)
	dueAt := time.Date(2026, 10, 2, 12, 0, 0, 0, time.UTC)
	result := todoVO(model.TodoItem{
		BaseEntity: model.BaseEntity{CreatedAt: createdAt, UpdatedAt: createdAt},
		ID:         3, Title: "task", Priority: model.TodoPriorityHigh, Status: model.TodoStatusPending, DueAt: &dueAt,
	})
	if result.DueAt == nil || *result.DueAt != "2026-10-02T20:00:00+08:00" {
		t.Fatalf("unexpected dueAt: %#v", result.DueAt)
	}
	if result.ReminderAt != nil || result.RemindedAt != nil || result.CompletedAt != nil {
		t.Fatalf("optional times must stay null: %#v", result)
	}
	if result.CreatedAt != "2026-10-01T10:00:00+08:00" {
		t.Fatalf("unexpected createdAt: %s", result.CreatedAt)
	}
}
