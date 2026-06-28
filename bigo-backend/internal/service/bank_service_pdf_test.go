package service

import (
	"testing"

	"bigo-backend-go/internal/model/dto"
)

func TestBuildPaperQuestionSectionsGroupsByTypeInExamOrder(t *testing.T) {
	questions := []dto.BankQuestionVO{
		{ID: 1, Type: "填空题", Title: "blank 1"},
		{ID: 2, Type: "单选题", Title: "single 1"},
		{ID: 3, Type: "判断题", Title: "judge 1"},
		{ID: 4, Type: "multi", Title: "multi 1"},
		{ID: 5, Type: "简答题", Title: "open 1"},
		{ID: 6, Type: "single", Title: "single 2"},
	}

	sections := buildPaperQuestionSections(questions)

	expected := []struct {
		questionType string
		label        string
		ids          []int64
	}{
		{questionType: "single", label: "单选题", ids: []int64{2, 6}},
		{questionType: "multi", label: "多选题", ids: []int64{4}},
		{questionType: "judge", label: "判断题", ids: []int64{3}},
		{questionType: "blank", label: "填空题", ids: []int64{1}},
		{questionType: "open", label: "问答题", ids: []int64{5}},
	}
	if len(sections) != len(expected) {
		t.Fatalf("expected %d sections, got %d", len(expected), len(sections))
	}
	for index, item := range expected {
		section := sections[index]
		if section.Type != item.questionType {
			t.Fatalf("section %d expected type %s, got %s", index, item.questionType, section.Type)
		}
		if section.Label != item.label {
			t.Fatalf("section %d expected label %s, got %s", index, item.label, section.Label)
		}
		if len(section.Questions) != len(item.ids) {
			t.Fatalf("section %d expected %d questions, got %d", index, len(item.ids), len(section.Questions))
		}
		for questionIndex, id := range item.ids {
			if section.Questions[questionIndex].ID != id {
				t.Fatalf("section %d question %d expected id %d, got %d", index, questionIndex, id, section.Questions[questionIndex].ID)
			}
		}
	}
}

func TestFormatPaperQuestionTitleIncludesShortInlineAnswer(t *testing.T) {
	title, wroteInlineAnswer := formatPaperQuestionTitle(3, dto.BankQuestionVO{
		Type:   "single",
		Title:  "Spring Security 默认使用的加密算法是( )。",
		Answer: "D",
	}, true)

	if !wroteInlineAnswer {
		t.Fatalf("expected short answer to be written in title")
	}
	expected := "3. Spring Security 默认使用的加密算法是( )。（D）"
	if title != expected {
		t.Fatalf("expected title %q, got %q", expected, title)
	}
}

func TestFormatPaperQuestionTitleLeavesLongInlineAnswerForBody(t *testing.T) {
	title, wroteInlineAnswer := formatPaperQuestionTitle(8, dto.BankQuestionVO{
		Type:   "open",
		Title:  "请简述 Spring Security 的四条特点。",
		Answer: "对认证和授权提供完整支持\n基于 Servlet Filter 过滤器链工作\n内置常见安全防护能力\n扩展性强",
	}, true)

	if wroteInlineAnswer {
		t.Fatalf("expected long answer to be written in question body")
	}
	expected := "8. 请简述 Spring Security 的四条特点。"
	if title != expected {
		t.Fatalf("expected title %q, got %q", expected, title)
	}
}

func TestParseExamBaoQuestionText(t *testing.T) {
	content := `第1章作业（中升本）
其他题
1. 以下哪一项不是软件的特点（ ）。
A. 抽象性
B. 实体性
C. 复杂性
D. 高成本
答案：B
2. 软件工程的目标是生产出高质量的软件。( )
A. 对
B. 错
答案：A`

	questions, err := parseExamBaoQuestionText(content)
	if err != nil {
		t.Fatalf("expected exam bao text to parse: %v", err)
	}
	if len(questions) != 2 {
		t.Fatalf("expected 2 questions, got %d", len(questions))
	}
	if questions[0].Type != "single" {
		t.Fatalf("expected first question single, got %s", questions[0].Type)
	}
	if questions[0].Answer != "B" {
		t.Fatalf("expected first answer B, got %s", questions[0].Answer)
	}
	if len(questions[0].Options) != 4 || questions[0].Options[1] != "实体性" {
		t.Fatalf("unexpected first options: %#v", questions[0].Options)
	}
	if questions[1].Type != "judge" {
		t.Fatalf("expected second question judge, got %s", questions[1].Type)
	}
	if questions[1].Answer != "A" {
		t.Fatalf("expected second answer A, got %s", questions[1].Answer)
	}
}
