package service

import "testing"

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
