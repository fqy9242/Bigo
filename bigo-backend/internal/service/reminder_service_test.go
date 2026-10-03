package service

import (
	"bytes"
	"encoding/base64"
	"errors"
	"net"
	"os"
	"path/filepath"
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

func TestWriteMailAttachmentStreamsFileContent(t *testing.T) {
	payload := bytes.Repeat([]byte("database-backup-data\n"), 20)
	path := filepath.Join(t.TempDir(), "backup.sql.gz")
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatal(err)
	}

	var output bytes.Buffer
	if err := writeMailAttachment(&output, &mailAttachment{FilePath: path}); err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(output.String(), "\r\n", ""))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decoded, payload) {
		t.Fatal("streamed attachment content changed during base64 encoding")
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

func TestInitialReminderWorkerRunCatchesUpAfterSixThirty(t *testing.T) {
	location := time.FixedZone("CST", 8*60*60)
	before := time.Date(2026, time.October, 3, 6, 20, 0, 0, location)
	after := time.Date(2026, time.October, 3, 9, 30, 0, 0, location)

	if got, want := initialReminderWorkerRun(before), time.Date(2026, time.October, 3, 6, 30, 0, 0, location); !got.Equal(want) {
		t.Fatalf("expected first run %v, got %v", want, got)
	}
	if got := initialReminderWorkerRun(after); !got.Equal(after) {
		t.Fatalf("startup after 06:30 must immediately recover unsent reminders, got %v", got)
	}
}

func TestNextReminderWorkerRunRetriesFailures(t *testing.T) {
	location := time.FixedZone("CST", 8*60*60)
	now := time.Date(2026, time.October, 3, 6, 32, 0, 0, location)

	if got, want := nextReminderWorkerRun(now, true), now.Add(wrongBookReminderRetryDelay); !got.Equal(want) {
		t.Fatalf("expected failed scan retry at %v, got %v", want, got)
	}
	if got, want := nextReminderWorkerRun(now, false), time.Date(2026, time.October, 4, 6, 30, 0, 0, location); !got.Equal(want) {
		t.Fatalf("expected successful scan next day at %v, got %v", want, got)
	}
}

type temporaryTimeoutError struct{}

func (temporaryTimeoutError) Error() string   { return "temporary timeout" }
func (temporaryTimeoutError) Timeout() bool   { return true }
func (temporaryTimeoutError) Temporary() bool { return true }

func TestRetryMailSendRetriesTransientNetworkFailure(t *testing.T) {
	attempts := 0
	var slept []time.Duration
	err := retryMailSend(
		func() error {
			attempts++
			if attempts < 3 {
				return &net.OpError{Op: "write", Net: "tcp", Err: temporaryTimeoutError{}}
			}
			return nil
		},
		func(delay time.Duration) { slept = append(slept, delay) },
		[]time.Duration{time.Second, 2 * time.Second},
	)
	if err != nil || attempts != 3 {
		t.Fatalf("expected transient send to succeed on third attempt, attempts=%d err=%v", attempts, err)
	}
	if len(slept) != 2 || slept[0] != time.Second || slept[1] != 2*time.Second {
		t.Fatalf("unexpected retry delays: %v", slept)
	}
}

func TestRetryMailSendDoesNotRetryPermanentFailure(t *testing.T) {
	attempts := 0
	want := errors.New("authentication failed")
	err := retryMailSend(
		func() error {
			attempts++
			return want
		},
		func(time.Duration) { t.Fatal("permanent failure must not sleep") },
		[]time.Duration{time.Second, 2 * time.Second},
	)
	if !errors.Is(err, want) || attempts != 1 {
		t.Fatalf("expected one permanent-failure attempt, attempts=%d err=%v", attempts, err)
	}
}
