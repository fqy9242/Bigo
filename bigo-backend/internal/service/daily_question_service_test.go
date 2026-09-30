package service

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

func TestNormalizeDailyQuestionConfig(t *testing.T) {
	config, err := normalizeDailyQuestionConfig(dto.SaveDailyQuestionConfigRequest{
		Enabled:         true,
		BankIDs:         []int64{7, 2, 7, 0},
		QuestionTypes:   []string{"OPEN", "single", "open"},
		Chapters:        []string{" 树 ", "tree", "树"},
		Strategy:        "wrong_first",
		QuestionCount:   5,
		Weekdays:        []int{7, 1, 1},
		AvoidRepeatDays: 30,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(config.BankIDs, []int64{2, 7}) {
		t.Fatalf("unexpected bank ids: %#v", config.BankIDs)
	}
	if !reflect.DeepEqual(config.QuestionTypes, []string{"open", "single"}) {
		t.Fatalf("unexpected question types: %#v", config.QuestionTypes)
	}
	if !reflect.DeepEqual(config.Weekdays, []int{1, 7}) {
		t.Fatalf("unexpected weekdays: %#v", config.Weekdays)
	}
	if !reflect.DeepEqual(config.Chapters, []string{"tree", "树"}) {
		t.Fatalf("unexpected chapters: %#v", config.Chapters)
	}
}

func TestNormalizeDailyQuestionConfigDefaults(t *testing.T) {
	config, err := normalizeDailyQuestionConfig(dto.SaveDailyQuestionConfigRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if config.QuestionCount != 1 || config.Strategy != dailyQuestionStrategyBalanced {
		t.Fatalf("unexpected defaults: %#v", config)
	}
	if !reflect.DeepEqual(config.Weekdays, []int{1, 2, 3, 4, 5, 6, 7}) {
		t.Fatalf("empty weekdays should mean every day: %#v", config.Weekdays)
	}
}

func TestNormalizeDailyQuestionConfigRejectsInvalidValues(t *testing.T) {
	tests := []dto.SaveDailyQuestionConfigRequest{
		{QuestionCount: 11},
		{QuestionCount: 1, Strategy: "newest"},
		{QuestionCount: 1, QuestionTypes: []string{"calculation"}},
		{QuestionCount: 1, Weekdays: []int{0}},
		{QuestionCount: 1, AvoidRepeatDays: -1},
	}
	for index, req := range tests {
		if _, err := normalizeDailyQuestionConfig(req); err == nil {
			t.Fatalf("case %d should fail", index)
		}
	}
}

func TestDailyQuestionConfigEffectiveDate(t *testing.T) {
	today := time.Date(2026, time.September, 29, 0, 0, 0, 0, time.FixedZone("CST", 8*60*60))
	if got := dailyQuestionConfigEffectiveDate(false, nil, today); !got.Equal(today) {
		t.Fatalf("first config should take effect today, got %v", got)
	}
	current := &model.DailyQuestionConfig{EffectiveDate: today}
	if got := dailyQuestionConfigEffectiveDate(true, current, today); !got.Equal(today.AddDate(0, 0, 1)) {
		t.Fatalf("config update should take effect tomorrow, got %v", got)
	}
	pending := &model.DailyQuestionConfig{EffectiveDate: today.AddDate(0, 0, 1)}
	if got := dailyQuestionConfigEffectiveDate(true, pending, today); !got.Equal(pending.EffectiveDate) {
		t.Fatalf("same-day edits should update the pending version, got %v", got)
	}
}

func TestDailyQuestionRunsOnUsesISOWeekday(t *testing.T) {
	config := model.DailyQuestionConfig{WeekdaysJSON: `[1,7]`}
	monday := time.Date(2026, time.September, 28, 0, 0, 0, 0, time.UTC)
	sunday := time.Date(2026, time.October, 4, 0, 0, 0, 0, time.UTC)
	tuesday := monday.AddDate(0, 0, 1)
	if !dailyQuestionRunsOn(config, monday) || !dailyQuestionRunsOn(config, sunday) {
		t.Fatal("Monday and Sunday should be scheduled")
	}
	if dailyQuestionRunsOn(config, tuesday) {
		t.Fatal("Tuesday should not be scheduled")
	}
}

func TestFilterDailyQuestionItemsNormalizesLegacyTypesAndChapters(t *testing.T) {
	items := []model.QuestionItem{
		{ID: 1, QuestionType: "单选题", QuestionChapter: "树"},
		{ID: 2, QuestionType: "open", QuestionChapter: "图"},
		{ID: 3, QuestionType: "填空题", QuestionChapter: "树"},
	}
	filtered := filterDailyQuestionItems(items, []string{"single", "blank"}, []string{"树"})
	if len(filtered) != 2 || filtered[0].ID != 1 || filtered[1].ID != 3 {
		t.Fatalf("unexpected filtered questions: %#v", filtered)
	}
}

func TestSelectDailyQuestionCandidatesUsesSingleBankAndRepeatFallback(t *testing.T) {
	candidates := []dailyQuestionCandidate{
		{Item: model.QuestionItem{ID: 11, BankID: 1}, Unanswered: true},
		{Item: model.QuestionItem{ID: 12, BankID: 1}, Unanswered: true, Recent: true},
		{Item: model.QuestionItem{ID: 21, BankID: 2}, Unanswered: true},
		{Item: model.QuestionItem{ID: 22, BankID: 2}, Wrong: true, Recent: true},
		{Item: model.QuestionItem{ID: 23, BankID: 2}, Wrong: true, Recent: true},
	}
	bankID, selected := selectDailyQuestionCandidates(candidates, map[int64]int64{1: 0, 2: 3}, dailyQuestionStrategyBalanced, 2, "user:date")
	if bankID != 1 {
		t.Fatalf("balanced selection should prefer the less-used bank, got %d", bankID)
	}
	if len(selected) != 2 || selected[0].Recent {
		t.Fatalf("non-recent questions must be selected before repeat fallback: %#v", selected)
	}
	if selected[0].Item.BankID != selected[1].Item.BankID {
		t.Fatal("one assignment must never mix banks")
	}
}

func TestSelectDailyQuestionCandidatesPrioritizesWrongQuestions(t *testing.T) {
	candidates := []dailyQuestionCandidate{
		{Item: model.QuestionItem{ID: 1, BankID: 8}, Unanswered: true},
		{Item: model.QuestionItem{ID: 2, BankID: 8}, Wrong: true},
		{Item: model.QuestionItem{ID: 3, BankID: 8}},
	}
	_, selected := selectDailyQuestionCandidates(candidates, nil, dailyQuestionStrategyWrongFirst, 2, "stable")
	if len(selected) != 2 || selected[0].Item.ID != 2 {
		t.Fatalf("wrong question should be first: %#v", selected)
	}
}

func TestDailyQuestionAssignmentVOAppliesAssignmentProgress(t *testing.T) {
	questionsJSON, err := json.Marshal([]dto.BankQuestionVO{
		{ID: 9, Title: "first", Completed: false},
		{ID: 10, Title: "second", Completed: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.September, 29, 8, 30, 0, 0, time.UTC)
	assignment := model.DailyQuestionAssignment{
		BaseEntity:               model.BaseEntity{CreatedAt: now, UpdatedAt: now},
		ID:                       3,
		AssignmentDate:           now,
		QuestionIDsJSON:          `[9,10]`,
		QuestionsJSON:            string(questionsJSON),
		CompletedQuestionIDsJSON: `[9]`,
		Status:                   model.DailyQuestionStatusPending,
	}
	result, err := dailyQuestionAssignmentVO(assignment, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Questions[0].Completed || result.Questions[1].Completed {
		t.Fatalf("snapshot completion should be replaced by assignment progress: %#v", result.Questions)
	}
	if result.TotalCount != 2 || result.CompletedCount != 1 {
		t.Fatalf("unexpected counts: %#v", result)
	}
}

func TestOrderCompletedQuestionIDsIsScopedAndStable(t *testing.T) {
	result := orderCompletedQuestionIDs([]int64{7, 3, 9}, []int64{9, 100, 7, 7})
	if !reflect.DeepEqual(result, []int64{7, 9}) {
		t.Fatalf("unexpected completed ids: %#v", result)
	}
}

func TestDecodeInt64ListPreservesAssignmentOrder(t *testing.T) {
	result := decodeInt64List(`[9,3,9,0,7]`)
	if !reflect.DeepEqual(result, []int64{9, 3, 7}) {
		t.Fatalf("unexpected decoded ids: %#v", result)
	}
}
