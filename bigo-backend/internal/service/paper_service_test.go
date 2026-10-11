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

func TestNormalizePaperGradeItemsAcceptsChoiceLabelsWithOptionText(t *testing.T) {
	questions := []aiPaperQuestion{{ID: 1, Index: 1, Type: "single", ReferenceAnswer: "D. 4", MaxScore: 10}}
	items, total := normalizePaperGradeItems(questions, []aiPaperGradeItem{{
		QuestionID: 1, RecognizedAnswer: "D", Score: 0, Correct: false, Confidence: 95,
	}})
	if total != 10 || !items[0].Correct || items[0].AwardedScore != 10 || !strings.Contains(items[0].Feedback, "判定正确") {
		t.Fatalf("matching D and D. 4 must receive full credit, total=%v item=%#v", total, items[0])
	}
}

func TestNormalizePaperGradeItemsRewritesContradictoryObjectiveFeedback(t *testing.T) {
	questions := []aiPaperQuestion{
		{ID: 1, Index: 1, Type: "single", ReferenceAnswer: "A", MaxScore: 2},
		{ID: 2, Index: 2, Type: "judge", ReferenceAnswer: "正确", MaxScore: 2},
	}
	items, _ := normalizePaperGradeItems(questions, []aiPaperGradeItem{
		{
			QuestionID:       1,
			RecognizedAnswer: "C",
			Score:            2,
			Correct:          true,
			Confidence:       95,
			Feedback:         "学生选 C，与参考答案一致。",
		},
		{
			QuestionID:       2,
			RecognizedAnswer: "正确",
			Score:            0,
			Correct:          false,
			Confidence:       92,
			Feedback:         "学生作答错误。",
		},
	})

	if items[0].Correct || items[0].AwardedScore != 0 {
		t.Fatalf("expected mismatched objective answer to be wrong: %#v", items[0])
	}
	if items[0].Feedback != "识别作答：C；参考答案：A。判定错误。" {
		t.Fatalf("expected deterministic mismatch feedback, got %q", items[0].Feedback)
	}
	if !items[1].Correct || items[1].AwardedScore != 2 {
		t.Fatalf("expected matching objective answer to be correct: %#v", items[1])
	}
	if items[1].Feedback != "识别作答：正确；参考答案：正确。判定正确。" {
		t.Fatalf("expected deterministic match feedback, got %q", items[1].Feedback)
	}
}

func TestNormalizeStoredObjectivePaperFeedbackRepairsHistory(t *testing.T) {
	items := []dto.PaperGradeQuestionVO{
		{
			Type:             "single",
			RecognizedAnswer: "C",
			CorrectAnswer:    "A",
			Confidence:       95,
			Feedback:         "学生选 C，与参考答案一致。",
		},
		{
			Type:             "open",
			RecognizedAnswer: "开放题作答",
			CorrectAnswer:    "开放题参考",
			Confidence:       90,
			Feedback:         "开放题详细反馈应保留。",
		},
	}

	normalizeStoredObjectivePaperFeedback(items)

	if items[0].Feedback != "识别作答：C；参考答案：A。判定错误。" {
		t.Fatalf("expected stored objective feedback to be repaired, got %q", items[0].Feedback)
	}
	if items[1].Feedback != "开放题详细反馈应保留。" {
		t.Fatalf("expected open-question feedback to be preserved, got %q", items[1].Feedback)
	}
}

func TestNormalizePaperGradeItemsUsesAIJudgmentWhenObjectiveReferenceMissing(t *testing.T) {
	questions := []aiPaperQuestion{{
		ID:              64,
		Index:           2,
		Type:            "single",
		Title:           "缺少参考答案的选择题",
		ReferenceAnswer: "",
		MaxScore:        9.09,
	}}
	items, total := normalizePaperGradeItems(questions, []aiPaperGradeItem{{
		QuestionID:       64,
		RecognizedAnswer: "C",
		Score:            0,
		Correct:          true,
		Confidence:       95,
		Feedback:         "答案正确，选择 C，符合参考答案。",
	}})

	if total != 9.09 || len(items) != 1 || !items[0].Correct || items[0].AwardedScore != 9.09 {
		t.Fatalf("expected AI-correct objective answer without reference to receive full score: total=%v item=%#v", total, items)
	}
	if !strings.Contains(items[0].Feedback, "题库未设置参考答案") {
		t.Fatalf("expected transparent missing-reference feedback: %q", items[0].Feedback)
	}
	if strings.Contains(items[0].Feedback, "符合参考答案") {
		t.Fatalf("expected misleading reference claim to be removed: %q", items[0].Feedback)
	}
}

func TestNormalizePaperGradeItemsKeepsAIZeroWhenObjectiveReferenceMissing(t *testing.T) {
	questions := []aiPaperQuestion{{
		ID:              65,
		Index:           3,
		Type:            "judge",
		Title:           "缺少参考答案的判断题",
		ReferenceAnswer: " ",
		MaxScore:        4,
	}}
	items, total := normalizePaperGradeItems(questions, []aiPaperGradeItem{{
		QuestionID:       65,
		RecognizedAnswer: "错误",
		Score:            4,
		Correct:          false,
		Confidence:       88,
		Feedback:         "结论错误。",
	}})

	if total != 0 || len(items) != 1 || items[0].Correct || items[0].AwardedScore != 0 {
		t.Fatalf("expected AI-incorrect objective answer without reference to receive zero: total=%v item=%#v", total, items)
	}
	if !strings.Contains(items[0].Feedback, "题库未设置参考答案") {
		t.Fatalf("expected transparent missing-reference feedback: %q", items[0].Feedback)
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

func TestBuildPaperGradePromptExplainsMissingObjectiveReference(t *testing.T) {
	prompt := buildPaperGradePrompt([]aiPaperQuestion{{
		ID:       64,
		Index:    2,
		Type:     "single",
		Title:    "缺少参考答案的选择题",
		Options:  []string{"甲", "乙", "丙"},
		MaxScore: 9.09,
	}})

	for _, expected := range []string{
		"参考答案：[未设置]",
		"独立求解",
		"不得声称学生作答符合参考答案",
	} {
		if !strings.Contains(prompt, expected) {
			t.Fatalf("expected missing-reference prompt to contain %q", expected)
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
