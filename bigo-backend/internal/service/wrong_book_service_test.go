package service

import (
	"reflect"
	"testing"
	"time"

	"bigo-backend-go/internal/model"
)

func TestNormalizeReminderDaysSortsAndDeduplicates(t *testing.T) {
	days, err := normalizeReminderDays([]int{14, 1, 7, 7})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(days, []int{1, 7, 14}) {
		t.Fatalf("unexpected reminder days: %v", days)
	}
}

func TestApplyWrongBookReviewResultAdvancesAndMasters(t *testing.T) {
	book := model.WrongBook{
		ReminderEnabled:  true,
		ReminderDaysJSON: `[1,7]`,
	}
	now := time.Date(2026, time.September, 12, 9, 0, 0, 0, time.Local)
	item := model.WrongBookItem{ReviewStage: 0}

	applyWrongBookReviewResult(&item, book, true, now)
	if item.Mastered || item.ReviewStage != 1 || item.NextReviewAt == nil {
		t.Fatalf("expected second review stage, got %#v", item)
	}
	if expected := now.AddDate(0, 0, 7); !item.NextReviewAt.Equal(expected) {
		t.Fatalf("expected next review %v, got %v", expected, item.NextReviewAt)
	}

	applyWrongBookReviewResult(&item, book, true, *item.NextReviewAt)
	if !item.Mastered || item.NextReviewAt != nil {
		t.Fatalf("expected mastered item without next review, got %#v", item)
	}
}

func TestApplyWrongBookReviewResultResetsAfterWrongAnswer(t *testing.T) {
	book := model.WrongBook{
		ReminderEnabled:  true,
		ReminderDaysJSON: `[1,7,14]`,
	}
	now := time.Date(2026, time.September, 12, 9, 0, 0, 0, time.Local)
	item := model.WrongBookItem{ReviewStage: 2, Mastered: true}

	applyWrongBookReviewResult(&item, book, false, now)

	if item.Mastered || item.ReviewStage != 0 || item.NextReviewAt == nil {
		t.Fatalf("expected review cycle reset, got %#v", item)
	}
	if expected := now.AddDate(0, 0, 1); !item.NextReviewAt.Equal(expected) {
		t.Fatalf("expected next-day review %v, got %v", expected, item.NextReviewAt)
	}
}
