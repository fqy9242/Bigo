package service

import (
	"strings"
	"testing"

	"bigo-backend-go/internal/model/dto"
)

func TestObjectiveAnswersCompareLabelsRatherThanOptionText(t *testing.T) {
	tests := []struct {
		answer, reference, kind string
		want                    bool
	}{
		{"D", "D. 4", "single", true},
		{"D. 4", "D", "single", true},
		{"D，4", "D. 4", "single", true},
		{"d", "Ｄ．4", "single", true},
		{"(D)", "答案：D、4", "single", true},
		{"D", "**D. 4**", "single", true},
		{"D", "(D) 4", "single", true},
		{"C", "D. 4", "single", false},
		{"", "D. 4", "single", false},
		{"A或D", "D. 4", "single", false},
		{"AD", "AD", "single", false},
		{"C、A", "AC", "multi", true},
		{"A", "A,C", "multi", false},
		{"A,C,D", "AC", "multi", false},
		{"BD", "DB", "multi", true},
		{"AC", "A. 甲；C. 丙", "multi", true},
		{"A. 甲，C. 丙", "A", "multi", false},
		{"A. 甲；C. 丙", "A", "single", false},
		{"AC", "A. 甲\n(C) 丙", "multi", true},
		{"D", "D. Bigo 的第 4 个选项", "single", true},
		{"D", "D. BASIC", "single", true},
		{"I cannot determine", "A", "single", false},
		{"√", "正确", "judge", true},
		{"False", "错误", "judge", true},
		{"True", "错误", "judge", false},
		{"A", "true", "judge", true},
		{"B", "false", "judge", true},
		{"A", "正确", "judge", true},
		{"B", "F", "judge", true},
		{"A", "false", "judge", false},
		{"B", "true", "judge", false},
	}
	for _, test := range tests {
		if got := objectivePaperAnswerMatches(test.answer, test.reference, test.kind); got != test.want {
			t.Errorf("%s %q vs %q: got %v, want %v", test.kind, test.answer, test.reference, got, test.want)
		}
		if got := compareAnswer(test.reference, test.answer, test.kind); got != test.want {
			t.Errorf("practice %q vs %q: got %v, want %v", test.answer, test.reference, got, test.want)
		}
	}
}

func TestAmbiguousObjectiveReferenceCannotResetReviewCycle(t *testing.T) {
	items, _ := normalizePaperGradeItems([]aiPaperQuestion{{ID: 1, Type: "single", ReferenceAnswer: "4（对应选项未出现在题图范围内）", MaxScore: 10}},
		[]aiPaperGradeItem{{QuestionID: 1, RecognizedAnswer: "D，4", Score: 0, Correct: false, Confidence: 95}})
	if items[0].Confidence >= 60 || paperGradeUpdatesWrongBookReview(items[0]) || !strings.Contains(items[0].Feedback, "人工核对") {
		t.Fatalf("unresolved option mapping must require review, not reset the cycle: %#v", items[0])
	}
}

func TestCorrectedObjectiveResultRecalculatesTotalAndSummary(t *testing.T) {
	result := dto.PaperGradeResultVO{TotalScore: 20, EarnedScore: 6, Percentage: 30, Items: []dto.PaperGradeQuestionVO{
		{Type: "single", RecognizedAnswer: "D", CorrectAnswer: "D. 4", MaxScore: 10},
		{Type: "open", AwardedScore: 6, MaxScore: 10},
	}}
	if !recalculateStoredObjectivePaperResult(&result) || result.EarnedScore != 16 || result.Percentage != 80 {
		t.Fatalf("item correction must also correct the total: %#v", result)
	}
	if recalculateStoredObjectivePaperResult(&result) {
		t.Fatal("second repair must not replay a correction")
	}
}

func TestStoredObjectiveCorrectionRepairsScoresNotOnlyFeedback(t *testing.T) {
	items := []dto.PaperGradeQuestionVO{
		{Type: "single", RecognizedAnswer: "D", CorrectAnswer: "D. 4", MaxScore: 10, Confidence: 95},
		{Type: "open", RecognizedAnswer: "test", MaxScore: 10, AwardedScore: 6, Feedback: "keep"},
	}
	if !normalizeStoredObjectivePaperFeedback(items) || !items[0].Correct || items[0].AwardedScore != 10 || !strings.Contains(items[0].Feedback, "判定正确") {
		t.Fatalf("old false-negative score must be corrected: %#v", items)
	}
	if items[1].AwardedScore != 6 || items[1].Feedback != "keep" {
		t.Fatal("subjective grades must not be changed")
	}
	if normalizeStoredObjectivePaperFeedback(items) {
		t.Fatal("repair must be idempotent")
	}
}

func TestStoredAmbiguousObjectiveReferenceIsMarkedForManualReview(t *testing.T) {
	items := []dto.PaperGradeQuestionVO{{Type: "single", RecognizedAnswer: "D，4",
		CorrectAnswer: "4（对应选项未出现在题图范围内）", Confidence: 95, MaxScore: 10}}
	if !normalizeStoredObjectivePaperFeedback(items) || items[0].Confidence >= 60 ||
		!strings.Contains(items[0].Feedback, "人工核对") || paperGradeUpdatesWrongBookReview(items[0]) {
		t.Fatalf("an unresolved historical option mapping must not be presented as a verified wrong answer: %#v", items)
	}
	if items[0].Correct || items[0].AwardedScore != 0 || normalizeStoredObjectivePaperFeedback(items) {
		t.Fatal("uncertain history must retain the original estimate and the repair must be idempotent")
	}
}
