package service

import (
	"strings"
	"testing"
)

func TestBuildAIAnswerBatchesIsolatesImageQuestions(t *testing.T) {
	questions := []aiAnswerQuestion{
		{ID: 1, Title: "纯文本题"},
		{ID: 2, Title: "观察下图 ![拓扑](https://example.com/topology.png)"},
		{ID: 3, Title: "另一道纯文本题"},
	}

	batches := buildAIAnswerBatches(questions)
	if len(batches) != 3 {
		t.Fatalf("expected 3 batches, got %d", len(batches))
	}
	if batches[0].HasImages || !batches[1].HasImages || batches[2].HasImages {
		t.Fatalf("unexpected image batch flags: %#v", batches)
	}
	if len(batches[1].Questions) != 1 || batches[1].Questions[0].ID != 2 {
		t.Fatalf("image question was not isolated: %#v", batches[1])
	}
}

func TestBuildAIAnswerBatchesCapsTextBatchSize(t *testing.T) {
	questions := make([]aiAnswerQuestion, aiAnswerTextQuestionsPerBatch+1)
	for index := range questions {
		questions[index] = aiAnswerQuestion{ID: int64(index + 1), Title: "纯文本题"}
	}

	batches := buildAIAnswerBatches(questions)
	if len(batches) != 2 || len(batches[0].Questions) != aiAnswerTextQuestionsPerBatch || len(batches[1].Questions) != 1 {
		t.Fatalf("unexpected text batches: %#v", batches)
	}
}

func TestBuildAIAnswerBatchesIsolatesOpenQuestions(t *testing.T) {
	questions := []aiAnswerQuestion{
		{ID: 1, Type: "single", Title: "选择题"},
		{ID: 2, Type: "open", Title: "综合题"},
		{ID: 3, Type: "single", Title: "另一道选择题"},
	}

	batches := buildAIAnswerBatches(questions)
	if len(batches) != 3 {
		t.Fatalf("expected 3 batches, got %d", len(batches))
	}
	if len(batches[1].Questions) != 1 || batches[1].Questions[0].ID != 2 {
		t.Fatalf("open question was not isolated: %#v", batches[1])
	}
	if tokens := answerBatchMaxTokens(batches[1]); tokens != aiAnswerOpenMaxTokens {
		t.Fatalf("expected open-question token limit %d, got %d", aiAnswerOpenMaxTokens, tokens)
	}
}

func TestAnswerBatchMaxTokensKeepsChoiceOutputShort(t *testing.T) {
	batch := aiAnswerBatch{Questions: []aiAnswerQuestion{
		{ID: 1, Type: "single"},
		{ID: 2, Type: "multi"},
	}}
	expected := aiAnswerChoiceBaseMaxTokens + 2*aiAnswerChoiceTokensPerItem
	if tokens := answerBatchMaxTokens(batch); tokens != expected {
		t.Fatalf("expected choice token limit %d, got %d", expected, tokens)
	}
}

func TestBuildMissingAnswerPromptOmitsImageURLAndBoundsOpenAnswer(t *testing.T) {
	prompt := buildMissingAnswerPrompt([]aiAnswerQuestion{{
		ID:    7,
		Type:  "open",
		Title: "观察下图 ![题图](https://example.com/question.png)",
	}})
	if strings.Contains(prompt, "https://example.com/question.png") {
		t.Fatal("expected image URL to be removed from text prompt")
	}
	if !strings.Contains(prompt, "[题图已附]") || !strings.Contains(prompt, "1200 个汉字以内") {
		t.Fatalf("expected image marker and open-answer length bound, got: %s", prompt)
	}
}

func TestParseAIAnswerPayloadAcceptsFencedJSON(t *testing.T) {
	payload, err := parseAIAnswerPayload("```json\n{\"answers\":[{\"questionId\":7,\"answer\":\"B\"}]}\n```")
	if err != nil {
		t.Fatalf("parse answer payload: %v", err)
	}
	if len(payload.Answers) != 1 || payload.Answers[0].QuestionID != 7 || payload.Answers[0].Answer != "B" {
		t.Fatalf("unexpected payload: %#v", payload)
	}
}

func TestNormalizeGeneratedAnswerValidatesChoiceRange(t *testing.T) {
	question := aiAnswerQuestion{Type: "single", Options: []string{"甲", "乙", "丙", "丁"}}
	answer, err := normalizeGeneratedAnswer(question, "b")
	if err != nil || answer != "B" {
		t.Fatalf("expected B, got %q, err=%v", answer, err)
	}
	if _, err := normalizeGeneratedAnswer(question, "A,C"); err == nil {
		t.Fatal("expected multiple labels to be rejected for a single-choice question")
	}
	if _, err := normalizeGeneratedAnswer(question, "E"); err == nil {
		t.Fatal("expected out-of-range answer to be rejected")
	}
}
