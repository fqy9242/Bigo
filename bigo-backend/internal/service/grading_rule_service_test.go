package service

import (
	"testing"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

func TestMatchGradingRulesPrefersSpecificHighPriorityRule(t *testing.T) {
	rules := []model.GradingRule{
		{ID: 1, Name: "默认", QuestionType: "any", Priority: 0, Instruction: "默认规则", Enabled: true, BuiltIn: true},
		{ID: 2, Name: "主观题", QuestionType: "open", Priority: 10, Instruction: "主观题规则", Enabled: true, BuiltIn: true},
		{
			ID:             3,
			Name:           "数据结构暴力解",
			SubjectPattern: "数据结构",
			QuestionType:   "open",
			MinFullScore:   15,
			MaxFullScore:   15,
			Priority:       100,
			Instruction:    "正确暴力解给 10-13 分",
			Enabled:        true,
			BuiltIn:        true,
		},
		{ID: 4, Name: "未启用", QuestionType: "open", Priority: 200, Instruction: "不应命中", Enabled: false},
	}

	matches := matchGradingRules(rules, gradingRuleContext{
		SubjectName:  "408 数据结构",
		BankName:     "竞成408考点分类-数据结构",
		QuestionType: "open",
		QuestionText: "设计一个排序算法",
		MaxScore:     15,
	})

	if len(matches) != 3 {
		t.Fatalf("expected three matching rules, got %#v", matches)
	}
	if matches[0].ID != 3 || matches[1].ID != 2 || matches[2].ID != 1 {
		t.Fatalf("unexpected rule order: %#v", matches)
	}
}

func TestMatchGradingRulesRespectsQuestionAndScoreConditions(t *testing.T) {
	rule := model.GradingRule{
		ID:              8,
		Name:            "图算法 15 分规则",
		SubjectPattern:  "数据结构|算法",
		BankPattern:     "408",
		QuestionType:    "open",
		QuestionPattern: "图|最短路",
		MinFullScore:    15,
		MaxFullScore:    15,
		Instruction:     "规则",
		Enabled:         true,
	}

	matching := gradingRuleContext{
		SubjectName:  "数据结构",
		BankName:     "408 真题",
		QuestionType: "open",
		QuestionText: "求图的最短路径",
		MaxScore:     15,
	}
	if len(matchGradingRules([]model.GradingRule{rule}, matching)) != 1 {
		t.Fatal("expected rule to match")
	}

	matching.MaxScore = 10
	if len(matchGradingRules([]model.GradingRule{rule}, matching)) != 0 {
		t.Fatal("expected score mismatch to exclude rule")
	}
	matching.MaxScore = 15
	matching.QuestionText = "设计散列表"
	if len(matchGradingRules([]model.GradingRule{rule}, matching)) != 0 {
		t.Fatal("expected question keyword mismatch to exclude rule")
	}
}

func TestBuildCustomGradingRuleValidatesScoreRange(t *testing.T) {
	_, err := buildCustomGradingRule(1, validGradingRuleRequest(20, 10))
	if err == nil {
		t.Fatal("expected invalid score range error")
	}
}

func TestEnsureGradingRuleMutationAccessRequiresCustomRuleOwner(t *testing.T) {
	rule := model.GradingRule{OwnerUserID: 9}
	if err := ensureGradingRuleMutationAccess(9, rule); err != nil {
		t.Fatalf("expected owner to manage custom rule, got %v", err)
	}
	if err := ensureGradingRuleMutationAccess(10, rule); err == nil {
		t.Fatal("expected another user to be denied")
	}
}

func validGradingRuleRequest(minScore float64, maxScore float64) dto.SaveGradingRuleRequest {
	return dto.SaveGradingRuleRequest{
		Name:         "测试规则",
		QuestionType: "open",
		MinFullScore: minScore,
		MaxFullScore: maxScore,
		Instruction:  "按步骤给分",
		Enabled:      true,
	}
}
