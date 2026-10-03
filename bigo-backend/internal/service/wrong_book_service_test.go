package service

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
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

func TestBankQuestionCapturesUseSystemWrongBook(t *testing.T) {
	if !wrongBookCaptureUsesSystemBook(wrongBookSourceAutomatic) {
		t.Fatal("automatic practice mistakes must use the system wrong book")
	}
	if !wrongBookCaptureUsesSystemBook(wrongBookSourceManual) {
		t.Fatal("manual practice captures must use the system wrong book")
	}
	if wrongBookCaptureUsesSystemBook(wrongBookSourceAI) {
		t.Fatal("AI/image imports must keep using the user-selected import-default book")
	}
}

func TestWrongBookReviewDateRangeUsesNaturalDays(t *testing.T) {
	now := time.Date(2026, time.September, 16, 23, 45, 0, 0, time.Local)
	tomorrow := time.Date(2026, time.September, 17, 0, 0, 0, 0, time.Local)
	dayAfterTomorrow := time.Date(2026, time.September, 18, 0, 0, 0, 0, time.Local)

	start, end, err := wrongBookReviewDateRange("today", now)
	if err != nil || start != nil || end == nil || !end.Equal(tomorrow) {
		t.Fatalf("expected today's overdue-inclusive range to end at %v, got start=%v end=%v err=%v", tomorrow, start, end, err)
	}

	start, end, err = wrongBookReviewDateRange("tomorrow", now)
	if err != nil || start == nil || end == nil || !start.Equal(tomorrow) || !end.Equal(dayAfterTomorrow) {
		t.Fatalf("expected tomorrow range [%v, %v), got start=%v end=%v err=%v", tomorrow, dayAfterTomorrow, start, end, err)
	}

	start, end, err = wrongBookReviewDateRange("all", now)
	if err != nil || start != nil || end != nil {
		t.Fatalf("expected all scope without date bounds, got start=%v end=%v err=%v", start, end, err)
	}

	if _, _, err = wrongBookReviewDateRange("next-week", now); err == nil {
		t.Fatal("expected invalid review scope to fail")
	}
}

func TestNormalizeWrongBookQuestionTypeFilter(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{input: "", want: "all"},
		{input: " ALL ", want: "all"},
		{input: "single", want: "single"},
		{input: "单选题", want: "single"},
		{input: "multiple-choice", want: "multi"},
		{input: "判断题", want: "judge"},
		{input: "fill_blank", want: "blank"},
		{input: "简答题", want: "open"},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			got, err := NormalizeWrongBookQuestionTypeFilter(test.input)
			if err != nil || got != test.want {
				t.Fatalf("expected %q, got %q err=%v", test.want, got, err)
			}
		})
	}

	if _, err := NormalizeWrongBookQuestionTypeFilter("calculation"); err == nil {
		t.Fatal("expected unsupported question type to fail")
	}
}

func TestBuildWrongBookItemVONormalizesLegacyQuestionType(t *testing.T) {
	item, err := (&WrongBookService{}).buildItemVO(model.WrongBookItem{
		QuestionType: "填空题",
	}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if item.Type != "blank" {
		t.Fatalf("expected legacy question type to normalize to blank, got %q", item.Type)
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
	if expected := time.Date(2026, time.September, 19, 0, 0, 0, 0, time.Local); !item.NextReviewAt.Equal(expected) {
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
	previousReview := now.AddDate(0, 0, 30)
	previousReminder := now.Add(-time.Hour)
	previousResult := true
	item := model.WrongBookItem{
		ID:             42,
		WrongBookID:    7,
		ReviewStage:    2,
		Mastered:       true,
		NextReviewAt:   &previousReview,
		ReminderSentAt: &previousReminder,
		LastResult:     &previousResult,
	}

	applyWrongBookReviewResult(&item, book, false, now)

	if item.ID != 42 || item.WrongBookID != 7 {
		t.Fatalf("review reset must preserve the original wrong-book item identity: %#v", item)
	}
	if item.Mastered || item.ReviewStage != 0 || item.NextReviewAt == nil || item.ReminderSentAt != nil {
		t.Fatalf("expected review cycle reset, got %#v", item)
	}
	if item.LastResult == nil || *item.LastResult || item.LastReviewedAt == nil || !item.LastReviewedAt.Equal(now) {
		t.Fatalf("expected wrong review result to be recorded, got %#v", item)
	}
	if expected := time.Date(2026, time.September, 13, 0, 0, 0, 0, time.Local); !item.NextReviewAt.Equal(expected) {
		t.Fatalf("expected next-day review %v, got %v", expected, item.NextReviewAt)
	}
}

func TestRefreshWrongBookCycleKeepsIdentityAndClearsPreviousRound(t *testing.T) {
	now := time.Date(2026, time.September, 16, 11, 20, 0, 0, time.Local)
	previousReview := now.AddDate(0, 0, 7)
	previousReviewedAt := now.AddDate(0, 0, -2)
	previousReminder := now.AddDate(0, 0, -1)
	previousResult := true
	item := model.WrongBookItem{
		BaseEntity:     model.BaseEntity{DeletedAt: gorm.DeletedAt{Time: previousReviewedAt, Valid: true}},
		ID:             42,
		WrongBookID:    7,
		UserID:         3,
		ReviewStage:    2,
		Mastered:       true,
		NextReviewAt:   &previousReview,
		LastReviewedAt: &previousReviewedAt,
		LastResult:     &previousResult,
		ReminderSentAt: &previousReminder,
	}
	book := model.WrongBook{BaseEntity: model.BaseEntity{}, ID: 7, UserID: 9, ReminderEnabled: true, ReminderDaysJSON: `[1,7]`}

	refreshWrongBookCycle(&item, book, now)

	if item.ID != 42 || item.WrongBookID != 7 || item.UserID != 9 {
		t.Fatalf("refresh must preserve identity and repair ownership: %#v", item)
	}
	if item.Mastered || item.ReviewStage != 0 || item.DeletedAt.Valid {
		t.Fatalf("expected active first review round, got %#v", item)
	}
	if item.LastReviewedAt != nil || item.LastResult != nil || item.ReminderSentAt != nil {
		t.Fatalf("expected previous review state to be cleared, got %#v", item)
	}
	if !item.CreatedAt.Equal(now) {
		t.Fatalf("expected refreshed item to become newest, got %v", item.CreatedAt)
	}
	wantNext := time.Date(2026, time.September, 17, 0, 0, 0, 0, time.Local)
	if item.NextReviewAt == nil || !item.NextReviewAt.Equal(wantNext) {
		t.Fatalf("expected next review %v, got %v", wantNext, item.NextReviewAt)
	}
}

func TestPaperGradeUpdatesWrongBookReviewOnlyForReliableRecognizedAnswers(t *testing.T) {
	tests := []struct {
		name string
		item dto.PaperGradeQuestionVO
		want bool
	}{
		{name: "wrong answer with sufficient confidence refreshes cycle", item: dto.PaperGradeQuestionVO{Correct: false, Confidence: 60, RecognizedAnswer: "B"}, want: true},
		{name: "low confidence does not mutate review", item: dto.PaperGradeQuestionVO{Correct: false, Confidence: 59, RecognizedAnswer: "B"}, want: false},
		{name: "missing recognized answer does not mutate review", item: dto.PaperGradeQuestionVO{Correct: false, Confidence: 99}, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if actual := paperGradeUpdatesWrongBookReview(test.item); actual != test.want {
				t.Fatalf("expected %v, got %v", test.want, actual)
			}
		})
	}
}

func TestWrongBookReviewTargetIndexesIncludeEquivalentHistoricalDuplicates(t *testing.T) {
	items := []model.WrongBookItem{
		{ID: 64, QuestionTitle: "同一道历史错题", QuestionType: "open", OptionsJSON: `[]`},
		{ID: 65, QuestionTitle: "  同一道历史错题  ", QuestionType: "open", OptionsJSON: `[]`},
		{ID: 66, QuestionTitle: "另一道题", QuestionType: "open", OptionsJSON: `[]`},
	}

	targets := wrongBookReviewTargetIndexes(items, 65)
	if !reflect.DeepEqual(targets, []int{0, 1}) {
		t.Fatalf("expected both equivalent wrong-book items to share the review result, got %#v", targets)
	}
}

func TestApplyPaperGradesAdvancesEquivalentHistoricalDuplicatesTogether(t *testing.T) {
	now := time.Date(2026, time.September, 16, 9, 24, 0, 0, time.Local)
	due := time.Date(2026, time.September, 16, 0, 0, 0, 0, time.Local)
	items := []model.WrongBookItem{
		{ID: 64, QuestionTitle: "同一道历史错题", QuestionType: "open", OptionsJSON: `[]`, NextReviewAt: &due},
		{ID: 65, QuestionTitle: "  同一道历史错题  ", QuestionType: "open", OptionsJSON: `[]`, NextReviewAt: &due},
		{ID: 66, QuestionTitle: "另一道题", QuestionType: "open", OptionsJSON: `[]`, NextReviewAt: &due},
	}
	book := model.WrongBook{ReminderEnabled: true, ReminderDaysJSON: `[1,7,14]`}
	grades := []dto.PaperGradeQuestionVO{{
		QuestionID:       65,
		Correct:          true,
		Confidence:       95,
		RecognizedAnswer: "答案正确",
	}}

	changed := applyPaperGradesToWrongBookItems(items, book, grades, now)
	if !reflect.DeepEqual(changed, []int{0, 1}) {
		t.Fatalf("expected both duplicate items to be changed, got %#v", changed)
	}
	wantNext := time.Date(2026, time.September, 23, 0, 0, 0, 0, time.Local)
	for _, index := range []int{0, 1} {
		if items[index].ReviewStage != 1 || items[index].LastResult == nil || !*items[index].LastResult {
			t.Fatalf("expected duplicate item %d to advance after correct grading, got %#v", items[index].ID, items[index])
		}
		if items[index].NextReviewAt == nil || !items[index].NextReviewAt.Equal(wantNext) {
			t.Fatalf("expected duplicate item %d next review at %v, got %v", items[index].ID, wantNext, items[index].NextReviewAt)
		}
	}
	if items[2].ReviewStage != 0 || items[2].LastReviewedAt != nil || !items[2].NextReviewAt.Equal(due) {
		t.Fatalf("unrelated item must stay unchanged, got %#v", items[2])
	}
}

func TestApplyWrongBookMoveUsesTargetSchedule(t *testing.T) {
	now := time.Date(2026, 9, 14, 8, 0, 0, 0, time.Local)
	target := model.WrongBook{
		ID:               9,
		ReminderEnabled:  true,
		ReminderDaysJSON: `[2,7]`,
	}
	item := model.WrongBookItem{WrongBookID: 3, UserID: 4, ReviewStage: 2, Mastered: true}
	target.UserID = 12

	applyWrongBookMove(&item, target, now)

	if item.WrongBookID != target.ID || item.UserID != target.UserID || item.ReviewStage != 0 || item.Mastered {
		t.Fatalf("unexpected moved item state: %+v", item)
	}
	want := time.Date(2026, time.September, 16, 0, 0, 0, 0, time.Local)
	if item.NextReviewAt == nil || !item.NextReviewAt.Equal(want) {
		t.Fatalf("expected first target review at %v, got %v", want, item.NextReviewAt)
	}
}

func TestWrongBookItemsForOwnedBookUsesBookAsOwnershipBoundary(t *testing.T) {
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       "gorm:gorm@tcp(127.0.0.1:9910)/gorm?charset=utf8mb4&parseTime=True&loc=Local",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}

	var items []model.WrongBookItem
	statement := wrongBookItemsForOwnedBook(db, model.WrongBook{ID: 9, UserID: 12}).
		Where("mastered = ?", false).
		Find(&items).Statement
	sql := statement.SQL.String()
	if !strings.Contains(sql, "wrong_book_id") {
		t.Fatalf("expected book scope in query: %s", sql)
	}
	if strings.Contains(sql, "user_id") {
		t.Fatalf("item user_id must not hide legacy rows after book ownership was verified: %s", sql)
	}
}

func TestOrderWrongBookItemsNewestFirstUsesAddedDateAndStableID(t *testing.T) {
	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       "gorm:gorm@tcp(127.0.0.1:9910)/gorm?charset=utf8mb4&parseTime=True&loc=Local",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatal(err)
	}

	var items []model.WrongBookItem
	statement := orderWrongBookItemsNewestFirst(db.Model(&model.WrongBookItem{})).Find(&items).Statement
	sql := statement.SQL.String()
	if !strings.Contains(sql, "ORDER BY wrong_book_item.created_at DESC, wrong_book_item.id DESC") {
		t.Fatalf("expected newest wrong-book items first: %s", sql)
	}
}

func TestApplyWrongBookMoveClearsScheduleWhenTargetReminderDisabled(t *testing.T) {
	now := time.Date(2026, 9, 14, 8, 0, 0, 0, time.Local)
	next := now.AddDate(0, 0, 30)
	item := model.WrongBookItem{WrongBookID: 3, ReviewStage: 2, NextReviewAt: &next, Mastered: true}

	applyWrongBookMove(&item, model.WrongBook{ID: 10}, now)

	if item.NextReviewAt != nil || item.ReviewStage != 0 || item.Mastered {
		t.Fatalf("expected disabled target schedule to be cleared, got %+v", item)
	}
}

func TestBuildCustomWrongBookPDF(t *testing.T) {
	data, err := buildCustomWrongBookPDF(model.WrongBook{Name: "定期复盘"}, []model.WrongBookItem{{
		ID:            1,
		QuestionTitle: "计算 $1+1$ 的结果。",
		QuestionType:  "open",
		Answer:        "2",
	}}, false, "BGTEST")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF")) {
		t.Fatal("expected generated PDF data")
	}
}

func TestWrongBookPaperQuestionsPreferOCRWhenRecognitionIsComplete(t *testing.T) {
	questions := wrongBookPaperQuestions([]model.WrongBookItem{{
		ID:            7,
		SourceType:    wrongBookSourceAI,
		QuestionTitle: `求极限 $\\lim_{x \\to 0} \\frac{\\sin x}{x}$。`,
		QuestionType:  "single",
		OptionsJSON:   `["A. 0","B. 1","C. 2","D. 不存在"]`,
		ImageURLsJSON: `["https://example.com/full-question.png"]`,
	}})

	if len(questions) != 1 {
		t.Fatalf("expected one question, got %d", len(questions))
	}
	if !strings.Contains(questions[0].Title, `\\frac`) {
		t.Fatalf("expected complete OCR text to be exported: %q", questions[0].Title)
	}
	if strings.Contains(questions[0].Title, "full-question.png") {
		t.Fatalf("expected original image to be omitted for complete OCR: %q", questions[0].Title)
	}
	if len(questions[0].Options) != 4 {
		t.Fatalf("expected OCR options to be retained, got %#v", questions[0].Options)
	}
}

func TestWrongBookPaperQuestionsUseOriginalImageWhenOCRIsIncomplete(t *testing.T) {
	questions := wrongBookPaperQuestions([]model.WrongBookItem{{
		ID:            8,
		SourceType:    wrongBookSourceAI,
		QuestionTitle: "[无法识别] 图中缺少关键公式",
		QuestionType:  "single",
		OptionsJSON:   `["A. 选项不完整"]`,
		ImageURLsJSON: `["https://example.com/full-question.png"]`,
	}})

	if len(questions) != 1 {
		t.Fatalf("expected one question, got %d", len(questions))
	}
	if questions[0].Title != "![](https://example.com/full-question.png)" {
		t.Fatalf("expected incomplete OCR to fall back to original image, got %q", questions[0].Title)
	}
}

func TestWrongBookPaperQuestionsPreferCompleteOCROverAIImageFlag(t *testing.T) {
	useOriginalImage := true
	questions := wrongBookPaperQuestions([]model.WrongBookItem{{
		ID:               9,
		SourceType:       wrongBookSourceAI,
		QuestionTitle:    `设函数 $f(x)=x^2$，求 $f'(x)$。`,
		QuestionType:     "open",
		ImageURLsJSON:    `["https://example.com/full-question.png"]`,
		UseOriginalImage: &useOriginalImage,
	}})

	if len(questions) != 1 {
		t.Fatalf("expected one question, got %d", len(questions))
	}
	if questions[0].Title != `设函数 $f(x)=x^2$，求 $f'(x)$。` {
		t.Fatalf("expected complete OCR text to take priority over the image flag, got %q", questions[0].Title)
	}
	if len(questions[0].Options) != 0 {
		t.Fatalf("expected no options for the open question, got %#v", questions[0].Options)
	}
}

func TestWrongBookPaperQuestionsRespectManualImageChoice(t *testing.T) {
	useOriginalImage := true
	questions := wrongBookPaperQuestions([]model.WrongBookItem{{
		ID:                11,
		SourceType:        wrongBookSourceAI,
		QuestionTitle:     `设函数 $f(x)=x^2$，求 $f'(x)$。`,
		QuestionType:      "open",
		ImageURLsJSON:     `["https://example.com/full-question.png"]`,
		UseOriginalImage:  &useOriginalImage,
		ImageChoiceManual: true,
	}})

	if len(questions) != 1 {
		t.Fatalf("expected one question, got %d", len(questions))
	}
	if questions[0].Title != "![](https://example.com/full-question.png)" {
		t.Fatalf("expected an explicit manual image choice to be preserved, got %q", questions[0].Title)
	}
}

func TestWrongBookPaperQuestionsUseOnlyOriginalImageWhenQuestionRequiresIt(t *testing.T) {
	useOriginalImage := true
	questions := wrongBookPaperQuestions([]model.WrongBookItem{{
		ID:               10,
		SourceType:       wrongBookSourceAI,
		QuestionTitle:    "如图所示，求图中数据结构的遍历顺序。",
		QuestionType:     "open",
		ImageURLsJSON:    `["https://example.com/question-crop.jpg"]`,
		UseOriginalImage: &useOriginalImage,
	}})

	if len(questions) != 1 {
		t.Fatalf("expected one question, got %d", len(questions))
	}
	if questions[0].Title != "![](https://example.com/question-crop.jpg)" {
		t.Fatalf("expected the required original image without duplicate OCR text, got %q", questions[0].Title)
	}
	if len(questions[0].Options) != 0 {
		t.Fatalf("expected OCR options to be omitted with the original image, got %#v", questions[0].Options)
	}
}

func TestWrongBookStoredQuestionImagesOmitsOriginalWhenOCRIsComplete(t *testing.T) {
	aiRequestedImage := true
	useOriginalImage, imageURLs := wrongBookStoredQuestionImages(
		dto.AIQuestionDraftVO{
			Title:            `设函数 $f(x)=x^2$，求 $f'(x)$。`,
			Type:             "open",
			Options:          []string{},
			UseOriginalImage: &aiRequestedImage,
		},
		1,
		nil,
		[]string{"https://example.com/upload.jpg"},
	)

	if useOriginalImage {
		t.Fatal("expected complete OCR-only question not to retain the uploaded image")
	}
	if len(imageURLs) != 0 {
		t.Fatalf("expected no stored question images, got %#v", imageURLs)
	}
}

func TestWrongBookStoredQuestionImagesFallsBackToUploadedImage(t *testing.T) {
	useOriginalImage, imageURLs := wrongBookStoredQuestionImages(
		dto.AIQuestionDraftVO{
			Title:   "[无法识别] 题干不完整",
			Type:    "single",
			Options: []string{"A. 选项不完整"},
		},
		1,
		nil,
		[]string{"https://example.com/upload.jpg"},
	)

	if !useOriginalImage {
		t.Fatal("expected incomplete OCR question to retain an image")
	}
	if len(imageURLs) != 1 || imageURLs[0] != "https://example.com/upload.jpg" {
		t.Fatalf("expected original image fallback, got %#v", imageURLs)
	}
}

func TestWrongBookPaperQuestionsDeduplicatesEquivalentAIItems(t *testing.T) {
	items := []model.WrongBookItem{
		{ID: 58, SourceType: wrongBookSourceAI, QuestionType: "blank", QuestionTitle: `求 $f'(x)$。`, OptionsJSON: `[]`},
		{ID: 59, SourceType: wrongBookSourceAI, QuestionType: "blank", QuestionTitle: "  求 $f'(x)$。  ", OptionsJSON: `[]`},
	}
	questions := wrongBookPaperQuestions(items)
	if len(questions) != 1 || questions[0].ID != 58 {
		t.Fatalf("expected equivalent AI items to be exported once, got %#v", questions)
	}
}

func TestBuildItemVOKeepsHiddenAIImageCollectionsNonNil(t *testing.T) {
	useOriginalImage := false
	item := model.WrongBookItem{
		ID:               48,
		WrongBookID:      2,
		SourceType:       wrongBookSourceAI,
		QuestionTitle:    `求函数 $f(x)=x^2$ 的导数。`,
		QuestionType:     "open",
		ImageURLsJSON:    `["https://example.com/original.png"]`,
		UseOriginalImage: &useOriginalImage,
	}

	result, err := DefaultWrongBookService.buildItemVO(item, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if result.ImageURLs == nil {
		t.Fatal("hidden AI images must serialize as [] instead of null")
	}
	if len(result.ImageURLs) != 0 {
		t.Fatalf("expected hidden AI images to stay empty, got %#v", result.ImageURLs)
	}
}

func TestApplyWrongBookItemContentEditUpdatesOnlyEditableContent(t *testing.T) {
	useOriginalImage := true
	nextReviewAt := time.Date(2026, time.September, 24, 0, 0, 0, 0, time.Local)
	item := model.WrongBookItem{
		ID:               61,
		SourceType:       wrongBookSourceAI,
		QuestionTitle:    "识别错误的题干",
		QuestionType:     "single",
		OptionsJSON:      `["旧选项一","旧选项二"]`,
		ImageURLsJSON:    `["https://example.com/source.png"]`,
		UseOriginalImage: &useOriginalImage,
		ReviewStage:      2,
		NextReviewAt:     &nextReviewAt,
		Mastered:         false,
	}

	err := applyWrongBookItemContentEdit(&item, dto.UpdateWrongBookItemRequest{
		Title:            `修正后的 $f(x)=x^2$ 题干`,
		Type:             "multi",
		Chapter:          "函数",
		Options:          []string{"A. 选项一", "B. 选项二", "C. 选项三"},
		Answer:           "A, C",
		Analysis:         "修正后的解析",
		UseOriginalImage: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if item.QuestionTitle != `修正后的 $f(x)=x^2$ 题干` || item.QuestionType != "multi" {
		t.Fatalf("unexpected edited item: %+v", item)
	}
	if item.OptionsJSON != `["选项一","选项二","选项三"]` {
		t.Fatalf("expected normalized options, got %s", item.OptionsJSON)
	}
	if item.UseOriginalImage == nil || *item.UseOriginalImage {
		t.Fatal("expected original image to be disabled")
	}
	if item.ReviewStage != 2 || item.NextReviewAt == nil || !item.NextReviewAt.Equal(nextReviewAt) || item.Mastered {
		t.Fatalf("content edit must preserve review progress: %+v", item)
	}
	questions := wrongBookPaperQuestions([]model.WrongBookItem{item})
	if len(questions) != 1 || strings.Contains(questions[0].Title, "source.png") {
		t.Fatalf("expected future papers to use corrected text without the original image, got %#v", questions)
	}
}

func TestApplyWrongBookItemContentEditRejectsLinkedQuestion(t *testing.T) {
	bankID, questionID := int64(3), int64(9)
	item := model.WrongBookItem{
		SourceType:   wrongBookSourceManual,
		BankID:       &bankID,
		QuestionID:   &questionID,
		QuestionType: "single",
	}
	err := applyWrongBookItemContentEdit(&item, dto.UpdateWrongBookItemRequest{
		Title:   "不应被修改",
		Type:    "single",
		Options: []string{"A", "B"},
	})
	if err == nil {
		t.Fatal("expected linked wrong-book item edit to be rejected")
	}
}

func TestBuildItemVONormalizesExistingOptionLabels(t *testing.T) {
	item := model.WrongBookItem{
		ID:            50,
		WrongBookID:   2,
		SourceType:    wrongBookSourceAI,
		QuestionTitle: "选择正确结论。",
		QuestionType:  "single",
		OptionsJSON:   `["(A) 第一项","（B） 第二项","C. 第三项"]`,
	}
	result, err := DefaultWrongBookService.buildItemVO(item, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	expected := []string{"第一项", "第二项", "第三项"}
	if !reflect.DeepEqual(result.Options, expected) {
		t.Fatalf("expected normalized option labels, got %#v", result.Options)
	}
}

func TestPlanWrongBookAIImportRefreshesExistingAndMergesBatchDuplicates(t *testing.T) {
	existing := []model.WrongBookItem{{
		ID:            58,
		QuestionTitle: `求 $f'(x)$。`,
		QuestionType:  "blank",
	}}
	drafts := []dto.AIQuestionDraftVO{
		{Title: ` 求 $f'(x)$。 `, Type: "fill"},
		{Title: "选择正确结论。", Type: "single", Options: []string{"(A) 第一项", "(B) 第二项"}},
		{Title: "选择正确结论。", Type: "single", Options: []string{"A. 第一项", "B. 第二项"}},
	}

	plan := planWrongBookAIImport(drafts, existing)
	if len(plan.RefreshItems) != 1 || plan.RefreshItems[0].ID != 58 {
		t.Fatalf("expected existing question to be refreshed once, got %#v", plan.RefreshItems)
	}
	if plan.MergedCount != 1 || len(plan.NewQuestions) != 1 {
		t.Fatalf("expected one new question and one merged batch duplicate, got %#v", plan)
	}
	if !reflect.DeepEqual(plan.NewQuestions[0].Options, []string{"第一项", "第二项"}) {
		t.Fatalf("expected accepted options to be normalized, got %#v", plan.NewQuestions[0].Options)
	}
}

func TestPlanWrongBookAIImportPrefersActiveDuplicate(t *testing.T) {
	deletedAt := time.Date(2026, time.September, 15, 8, 0, 0, 0, time.Local)
	existing := []model.WrongBookItem{
		{BaseEntity: model.BaseEntity{DeletedAt: gorm.DeletedAt{Time: deletedAt, Valid: true}}, ID: 60, QuestionTitle: "同一道题", QuestionType: "open"},
		{ID: 61, QuestionTitle: "同一道题", QuestionType: "open"},
	}

	plan := planWrongBookAIImport([]dto.AIQuestionDraftVO{{Title: "同一道题", Type: "open"}}, existing)
	if len(plan.NewQuestions) != 0 || len(plan.RefreshItems) != 1 || plan.RefreshItems[0].ID != 61 {
		t.Fatalf("expected active duplicate to be refreshed, got %#v", plan)
	}
}
