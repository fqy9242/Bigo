package service

import (
	"strings"
	"testing"

	"bigo-backend-go/internal/model/dto"
)

func TestBuildPercentagePaperScoresTotalsOneHundred(t *testing.T) {
	questions := []dto.BankQuestionVO{
		{ID: 1},
		{ID: 2},
		{ID: 3},
	}
	scores := buildPercentagePaperScores(questions)
	if scores[1] != 33.33 || scores[2] != 33.33 || scores[3] != 33.34 {
		t.Fatalf("unexpected percentage scores: %#v", scores)
	}
}

func TestPaperQuestionsInRenderOrderMatchesPDFSections(t *testing.T) {
	questions := []dto.BankQuestionVO{
		{ID: 1, Type: "open"},
		{ID: 2, Type: "single"},
		{ID: 3, Type: "blank"},
		{ID: 4, Type: "single"},
	}
	ordered := paperQuestionsInRenderOrder(questions)
	expected := []int64{2, 4, 3, 1}
	for index, questionID := range expected {
		if ordered[index].ID != questionID {
			t.Fatalf("expected question %d at index %d, got %d", questionID, index, ordered[index].ID)
		}
	}
}

func TestNormalizePaperGradeItemsEnforcesObjectiveAnswersAndBounds(t *testing.T) {
	questions := []aiPaperQuestion{
		{ID: 1, Index: 1, Type: "single", Title: "第一题", ReferenceAnswer: "A", MaxScore: 2},
		{ID: 2, Index: 2, Type: "open", Title: "第二题", ReferenceAnswer: "参考", MaxScore: 10},
		{ID: 3, Index: 3, Type: "blank", Title: "第三题", ReferenceAnswer: "答案", MaxScore: 5},
	}
	items, total := normalizePaperGradeItems(questions, []aiPaperGradeItem{
		{QuestionID: 1, RecognizedAnswer: "A", Score: 0.5, Correct: false, Confidence: 95},
		{QuestionID: 2, RecognizedAnswer: "作答", Score: 99, Correct: true, Confidence: 120},
	})

	if total != 12 {
		t.Fatalf("expected total 12, got %v", total)
	}
	if items[0].AwardedScore != 2 || !items[0].Correct {
		t.Fatalf("expected objective answer to receive full score: %#v", items[0])
	}
	if items[1].AwardedScore != 10 || items[1].Confidence != 100 {
		t.Fatalf("expected open score and confidence to be clamped: %#v", items[1])
	}
	if items[2].AwardedScore != 0 || !strings.Contains(items[2].Feedback, "人工核对") {
		t.Fatalf("expected missing AI item to require review: %#v", items[2])
	}
}

func TestBuildPaperGradePromptContainsStableQuestionIDsAndScores(t *testing.T) {
	prompt := buildPaperGradePrompt([]aiPaperQuestion{{
		ID:              42,
		Index:           3,
		Type:            "single",
		Title:           "题干",
		Options:         []string{"甲", "乙"},
		ReferenceAnswer: "B",
		SubQuestions:    []dto.OpenSubQuestionVO{{Title: "小问题干", Answer: "小问答案"}},
		MaxScore:        2.5,
		GradingRules: []appliedGradingRule{{
			ID:          9,
			Name:        "算法分档",
			Instruction: "正确暴力解给部分分",
			Priority:    80,
		}},
	}})
	for _, expected := range []string{
		"questionId=42",
		"试卷题号=3",
		"满分：2.5",
		"参考答案：B",
		"小问答案",
		"算法分档",
		"正确暴力解给部分分",
		"优先提供扫描增强图",
		"降低 confidence",
	} {
		if !strings.Contains(prompt, expected) {
			t.Fatalf("expected prompt to contain %q", expected)
		}
	}
}

func TestParsePaperGradePayloadAcceptsJSONCodeFence(t *testing.T) {
	payload, err := parsePaperGradePayload("```json\n{\"summary\":\"完成\",\"items\":[{\"questionId\":1,\"score\":2}]}\n```")
	if err != nil {
		t.Fatalf("expected payload to parse: %v", err)
	}
	if payload.Summary != "完成" || len(payload.Items) != 1 || payload.Items[0].QuestionID != 1 {
		t.Fatalf("unexpected payload: %#v", payload)
	}
}
