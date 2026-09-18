package service

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"bigo-backend-go/internal/model"
)

func TestWriteBase64MailPartWrapsLines(t *testing.T) {
	var output bytes.Buffer
	if err := writeBase64MailPart(&output, bytes.Repeat([]byte("a"), 120)); err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(output.String()), "\r\n") {
		if len(line) > 76 {
			t.Fatalf("base64 line exceeds 76 characters: %d", len(line))
		}
	}
}

func TestNextDailyReminderRunUsesSixThirty(t *testing.T) {
	location := time.FixedZone("CST", 8*60*60)
	tests := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{
			name: "before daily run",
			now:  time.Date(2026, time.September, 14, 6, 29, 0, 0, location),
			want: time.Date(2026, time.September, 14, 6, 30, 0, 0, location),
		},
		{
			name: "after daily run",
			now:  time.Date(2026, time.September, 14, 6, 31, 0, 0, location),
			want: time.Date(2026, time.September, 15, 6, 30, 0, 0, location),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := nextDailyReminderRun(test.now); !got.Equal(test.want) {
				t.Fatalf("expected next run %v, got %v", test.want, got)
			}
		})
	}
}

func TestReminderWasSentTodayIgnoresTimeOfDay(t *testing.T) {
	location := time.FixedZone("CST", 8*60*60)
	now := time.Date(2026, time.September, 14, 18, 20, 0, 0, location)
	sentSameDay := time.Date(2026, time.September, 14, 6, 30, 0, 0, location)
	sentPreviousDay := time.Date(2026, time.September, 13, 6, 30, 0, 0, location)

	if !reminderWasSentToday(model.WrongBookItem{ReminderSentAt: &sentSameDay}, now) {
		t.Fatal("expected a same-day reminder to count as sent")
	}
	if reminderWasSentToday(model.WrongBookItem{ReminderSentAt: &sentPreviousDay}, now) {
		t.Fatal("expected a previous-day reminder not to cover today's reminder")
	}
}

func TestReminderWasSentTodayDoesNotSuppressOverdueItemOnLaterDay(t *testing.T) {
	location := time.FixedZone("CST", 8*60*60)
	due := time.Date(2026, time.September, 14, 0, 0, 0, 0, location)
	sentOnDueDate := time.Date(2026, time.September, 14, 6, 30, 0, 0, location)
	now := time.Date(2026, time.September, 15, 6, 30, 0, 0, location)

	item := model.WrongBookItem{NextReviewAt: &due, ReminderSentAt: &sentOnDueDate}
	if reminderWasSentToday(item, now) {
		t.Fatal("an overdue item reminded on an earlier day must be eligible for today's review paper")
	}
}

func TestReminderDueDayEndIncludesWholeCalendarDay(t *testing.T) {
	location := time.FixedZone("CST", 8*60*60)
	now := time.Date(2026, time.September, 14, 6, 30, 0, 0, location)
	want := time.Date(2026, time.September, 15, 0, 0, 0, 0, location)
	if got := reminderDueDayEnd(now); !got.Equal(want) {
		t.Fatalf("expected due day end %v, got %v", want, got)
	}
}
