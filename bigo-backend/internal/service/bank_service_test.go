package service

import (
	"testing"

	"bigo-backend-go/internal/model"
)

func TestNormalizeQuestionSearchInput(t *testing.T) {
	page, size, keyword := normalizeQuestionSearchInput(-2, 500, "  TCP 三次握手  ")
	if page != 1 {
		t.Fatalf("expected page 1, got %d", page)
	}
	if size != 50 {
		t.Fatalf("expected size 50, got %d", size)
	}
	if keyword != "TCP 三次握手" {
		t.Fatalf("unexpected keyword: %q", keyword)
	}

	_, defaultSize, _ := normalizeQuestionSearchInput(2, 0, "")
	if defaultSize != 12 {
		t.Fatalf("expected default size 12, got %d", defaultSize)
	}
}

func TestClampStudyDuration(t *testing.T) {
	if got := clampStudyDuration(-1); got != 0 {
		t.Fatalf("expected negative duration to clamp to 0, got %d", got)
	}
	if got := clampStudyDuration(30); got != 30 {
		t.Fatalf("expected normal duration to be kept, got %d", got)
	}
	if got := clampStudyDuration(3 * 60 * 60); got != 2*60*60 {
		t.Fatalf("expected long duration to clamp to 2 hours, got %d", got)
	}
}

func TestEstimateDefeatRate(t *testing.T) {
	if got := estimateDefeatRate(0, 90); got != 0 {
		t.Fatalf("expected no questions to defeat 0, got %.1f", got)
	}
	if got := estimateDefeatRate(10, 80); got <= 0 || got > 99.9 {
		t.Fatalf("expected bounded positive defeat rate, got %.1f", got)
	}
}

func TestQuestionIsInWrongBook(t *testing.T) {
	correct := true
	wrong := false
	tests := []struct {
		name          string
		completed     bool
		correct       *bool
		manuallyAdded bool
		want          bool
	}{
		{name: "manual bookmark", manuallyAdded: true, want: true},
		{name: "wrong answer", completed: true, correct: &wrong, want: true},
		{name: "correct answer", completed: true, correct: &correct, want: false},
		{name: "unanswered", completed: false, correct: nil, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := questionIsInWrongBook(test.completed, test.correct, test.manuallyAdded); got != test.want {
				t.Fatalf("expected %v, got %v", test.want, got)
			}
		})
	}
}

func TestAIOpenAnswerBelowEightyIsWrongBookMaterial(t *testing.T) {
	correct := openQuestionScoreIsCorrect(79)
	if correct {
		t.Fatal("a 79-point AI answer must be marked wrong")
	}
	if !questionIsInWrongBook(true, &correct, false) {
		t.Fatal("a completed AI answer below 80 must be shown as added to the wrong book")
	}
	if !openQuestionScoreIsCorrect(80) {
		t.Fatal("an 80-point AI answer must pass")
	}
}

func TestNormalizeAnswerRecordLimit(t *testing.T) {
	tests := []struct {
		input int
		want  int
	}{
		{input: 0, want: 20},
		{input: -1, want: 20},
		{input: 25, want: 25},
		{input: 500, want: 100},
	}
	for _, test := range tests {
		if got := normalizeAnswerRecordLimit(test.input); got != test.want {
			t.Fatalf("normalizeAnswerRecordLimit(%d): expected %d, got %d", test.input, test.want, got)
		}
	}
}

func TestMarkQuestionManuallyWrongCreatesProgressAndHistory(t *testing.T) {
	progress := model.UserQuestionProgress{ID: 7, Completed: false}
	question := model.QuestionItem{
		ID:            23,
		BankID:        11,
		CorrectAnswer: "B",
	}

	record := markQuestionManuallyWrong(&progress, 3, question)

	if !progress.Completed || progress.CorrectFlag == nil || *progress.CorrectFlag {
		t.Fatalf("manual wrong-book capture must mark the question completed and wrong: %+v", progress)
	}
	if progress.UserID != 3 || progress.BankID != 11 || progress.QuestionID != 23 {
		t.Fatalf("unexpected progress ownership: %+v", progress)
	}
	if progress.SelectedAnswer != manualWrongAnswerLabel {
		t.Fatalf("expected an explicit offline-answer marker, got %q", progress.SelectedAnswer)
	}
	if record.UserID != 3 || record.BankID != 11 || record.QuestionID != 23 || record.Correct {
		t.Fatalf("unexpected manual answer history: %+v", record)
	}
	if record.UserAnswer != manualWrongAnswerLabel || record.CorrectAnswer != "B" {
		t.Fatalf("manual answer history must remain understandable: %+v", record)
	}
}
