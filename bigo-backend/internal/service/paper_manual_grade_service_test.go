package service

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

func manualBool(value bool) *bool { return &value }

func manualTestPaper() model.PaperExam {
	return model.PaperExam{ID: 42, UserID: 3, SourceType: paperSourceBank, BankID: 6,
		QuestionsJSON: `[{"id":11,"title":"单选题","type":"single","options":["A.1","B.2"],"answer":"B.2"},{"id":12,"title":"问答题","type":"open","answer":"答案"}]`}
}

func manualTestRequest() dto.ManualPaperGradeRequest {
	return dto.ManualPaperGradeRequest{RequestKey: "manual-request", Items: []dto.ManualPaperVerdictRequest{
		{QuestionID: 11, Correct: manualBool(true)}, {QuestionID: 12, Correct: manualBool(false)},
	}}
}

func TestManualGradeScoresAndVerdictsAreAuthoritative(t *testing.T) {
	paper, req := manualTestPaper(), manualTestRequest()
	// The user may explicitly mark "wrong" even if the printed answer is wrong;
	// this must not be run through AI/OCR matching or automatic repair.
	req.Items[0].Correct = manualBool(false)
	req.Items[1].Correct = manualBool(true)
	result, hash, err := buildManualPaperGrade(paper, req)
	if err != nil || result.EarnedScore != 50 || result.TotalScore != 100 || result.GradingMethod != "manual" || hash == "" {
		t.Fatalf("unexpected manual result: %#v %v", result, err)
	}
	if result.Items[0].Correct || !result.Items[1].Correct || result.Items[0].AwardedScore != 0 || result.Items[1].AwardedScore != 50 {
		t.Fatalf("manual verdicts were not retained: %#v", result.Items)
	}
	if recalculateStoredObjectivePaperResult(result) || result.EarnedScore != 50 {
		t.Fatal("objective repair must not alter manual verdicts")
	}
	if !paperGradeUpdatesWrongBookReview(result.Items[0]) || !paperGradeUpdatesWrongBookReview(result.Items[1]) {
		t.Fatal("both explicit verdicts must update review schedules")
	}
	// Input order does not affect the numbered snapshot, score or idempotency.
	req.Items[0], req.Items[1] = req.Items[1], req.Items[0]
	reordered, reorderedHash, err := buildManualPaperGrade(paper, req)
	if err != nil || reorderedHash != hash || reordered.Items[0].QuestionID != 11 {
		t.Fatal("request order changed the paper order or idempotency fingerprint")
	}
}

func TestManualGradeConfiguredAndPercentageScores(t *testing.T) {
	paper := manualTestPaper()
	paper.HasConfiguredScores, paper.TotalScore, paper.QuestionScoresJSON = true, 30, `{"11":10,"12":20}`
	result, _, err := buildManualPaperGrade(paper, manualTestRequest())
	if err != nil || result.EarnedScore != 10 || result.TotalScore != 30 || result.Percentage != 33.33 || result.ScoringMode != "configured" {
		t.Fatalf("configured score incorrect: %#v %v", result, err)
	}
	paper.HasConfiguredScores = false
	paper.QuestionsJSON = `[{"id":11},{"id":12},{"id":13}]`
	req := manualTestRequest()
	req.Items = append(req.Items, dto.ManualPaperVerdictRequest{QuestionID: 13, Correct: manualBool(true)})
	result, _, err = buildManualPaperGrade(paper, req)
	if err != nil || result.EarnedScore != 66.67 || result.TotalScore != 100 {
		t.Fatalf("equal-weight rounding incorrect: %#v %v", result, err)
	}
}

func TestManualGradeRejectsIncompleteDuplicateAndForeignQuestions(t *testing.T) {
	tests := []struct {
		name string
		edit func(*dto.ManualPaperGradeRequest)
	}{
		{"missing verdict", func(r *dto.ManualPaperGradeRequest) { r.Items[0].Correct = nil }},
		{"missing question", func(r *dto.ManualPaperGradeRequest) { r.Items = r.Items[:1] }},
		{"extra question", func(r *dto.ManualPaperGradeRequest) { r.Items = append(r.Items, r.Items[0]) }},
		{"duplicate", func(r *dto.ManualPaperGradeRequest) { r.Items[1].QuestionID = r.Items[0].QuestionID }},
		{"foreign question", func(r *dto.ManualPaperGradeRequest) { r.Items[1].QuestionID = 999 }},
		{"empty key", func(r *dto.ManualPaperGradeRequest) { r.RequestKey = " " }},
		{"long key", func(r *dto.ManualPaperGradeRequest) { r.RequestKey = strings.Repeat("x", 65) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := manualTestRequest()
			test.edit(&req)
			if result, _, err := buildManualPaperGrade(manualTestPaper(), req); err == nil || result != nil {
				t.Fatal("invalid verdict request accepted")
			}
		})
	}
}

func TestManualFormSeedsOnlyReliableLatestVerdicts(t *testing.T) {
	paper := manualTestPaper()
	latest := &model.PaperGrade{ID: 9, ResultJSON: `{"items":[{"questionId":11,"correct":false,"confidence":15,"recognizedAnswer":""},{"questionId":12,"correct":true,"confidence":99,"recognizedAnswer":"答案"}]}`}
	form, err := manualPaperGradeForm(paper, latest)
	if err != nil || form.BaseGradeID != 9 || form.Questions[0].Correct != nil || form.Questions[1].Correct == nil || !*form.Questions[1].Correct {
		t.Fatalf("wrong/unreliable prefilling: %#v %v", form, err)
	}
	encoded, _ := json.Marshal(form.Questions[0])
	if !strings.Contains(string(encoded), `"correct":null`) {
		t.Fatalf("embedded snapshot correctness leaked: %s", encoded)
	}
}

func TestManualGradeAppliesCorrectAndWrongToReviewIntervals(t *testing.T) {
	result, _, err := buildManualPaperGrade(manualTestPaper(), manualTestRequest())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.October, 20, 12, 0, 0, 0, time.Local)
	book := model.WrongBook{ReminderEnabled: true, ReminderDaysJSON: "[1,7,14,30]"}
	items := []model.WrongBookItem{{ID: 11, QuestionTitle: "first"}, {ID: 12, QuestionTitle: "second", ReviewStage: 2}}
	changed := applyPaperGradesToWrongBookItems(items, book, result.Items, now)
	if len(changed) != 2 || items[0].ReviewStage != 1 || items[0].NextReviewAt.Format("2006-01-02") != "2026-10-27" ||
		items[1].ReviewStage != 0 || items[1].NextReviewAt.Format("2006-01-02") != "2026-10-21" {
		t.Fatalf("manual verdict review intervals incorrect: %#v", items)
	}
}

func manualPaperRows(source string) *sqlmock.Rows {
	paper := manualTestPaper()
	return sqlmock.NewRows([]string{"id", "user_id", "bank_id", "source_type", "source_id", "questions_json"}).
		AddRow(paper.ID, paper.UserID, paper.BankID, source, 7, paper.QuestionsJSON)
}

func manualExpectStart(mock sqlmock.Sqlmock, source string) {
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .*FROM `paper_exam`.*FOR UPDATE").WithArgs(int64(42), int64(3), 1).WillReturnRows(manualPaperRows(source))
	mock.ExpectQuery("SELECT .*FROM `paper_grade`.*JSON_UNQUOTE").WithArgs(int64(42), int64(3), "manual-request", 1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery("SELECT count.*FROM `paper_grade_task`").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
}

func TestManualGradeStoresRecordAndReviewCycleInOneTransaction(t *testing.T) {
	for _, failUpdate := range []bool{false, true} {
		t.Run(map[bool]string{false: "commit", true: "rollback_on_record_failure"}[failUpdate], func(t *testing.T) {
			mock := newTaskTestDB(t)
			manualExpectStart(mock, paperSourceWrongBook)
			mock.ExpectQuery("SELECT .*FROM `paper_grade`.*ORDER BY id DESC").WillReturnRows(sqlmock.NewRows([]string{"id"}))
			mock.ExpectQuery("SELECT .*FROM `wrong_book`.*FOR UPDATE").WithArgs(int64(7), int64(3), 1).
				WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "reminder_enabled", "reminder_days_json"}).AddRow(7, 3, true, "[1,7,14,30]"))
			mock.ExpectQuery("SELECT .*FROM `wrong_book_item`.*FOR UPDATE").
				WillReturnRows(sqlmock.NewRows([]string{"id", "wrong_book_id", "user_id", "review_stage", "question_title"}).
					AddRow(11, 7, 3, 0, "first").AddRow(12, 7, 3, 2, "second"))
			mock.ExpectExec("UPDATE `wrong_book_item`").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec("UPDATE `wrong_book_item`").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec("INSERT INTO `paper_grade`").WillReturnResult(sqlmock.NewResult(10, 1))
			if failUpdate {
				mock.ExpectExec("UPDATE `paper_grade`").WillReturnError(errors.New("storage failure"))
				mock.ExpectRollback()
			} else {
				mock.ExpectExec("UPDATE `paper_grade`").WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
			}
			result, err := DefaultPaperManagementService.ManualGrade(3, 42, manualTestRequest())
			if failUpdate && err == nil {
				t.Fatal("failed persistence must roll back the schedule")
			}
			if !failUpdate && (err != nil || result.GradeID != 10 || result.EarnedScore != 50) {
				t.Fatalf("failed manual save: %#v %v", result, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestManualGradeDoesNotReapplyUnchangedVerdicts(t *testing.T) {
	mock := newTaskTestDB(t)
	manualExpectStart(mock, paperSourceWrongBook)
	req := manualTestRequest()
	req.BaseGradeID = 9
	previous, _, _ := buildManualPaperGrade(manualTestPaper(), req)
	encoded, _ := json.Marshal(previous)
	mock.ExpectQuery("SELECT .*FROM `paper_grade`.*ORDER BY id DESC").WillReturnRows(sqlmock.NewRows([]string{"id", "result_json"}).AddRow(9, string(encoded)))
	mock.ExpectQuery("SELECT .*FROM `wrong_book`.*FOR UPDATE").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id"}).AddRow(7, 3))
	// No wrong_book_item SELECT/UPDATE allowed: same outcomes are not a new cycle.
	mock.ExpectExec("INSERT INTO `paper_grade`").WillReturnResult(sqlmock.NewResult(10, 1))
	mock.ExpectExec("UPDATE `paper_grade`").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if _, err := DefaultPaperManagementService.ManualGrade(3, 42, req); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestManualGradeRetriesReturnSameRecordWithoutAdvancing(t *testing.T) {
	mock := newTaskTestDB(t)
	req := manualTestRequest()
	result, fingerprint, _ := buildManualPaperGrade(manualTestPaper(), req)
	result.GradeID = 10
	encoded, _ := json.Marshal(manualPaperStoredResult{*result, req.RequestKey, fingerprint, 0})
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .*FROM `paper_exam`.*FOR UPDATE").WillReturnRows(manualPaperRows(paperSourceBank))
	mock.ExpectQuery("SELECT .*FROM `paper_grade`.*JSON_UNQUOTE").WillReturnRows(sqlmock.NewRows([]string{"id", "result_json"}).AddRow(10, string(encoded)))
	mock.ExpectCommit()
	got, err := DefaultPaperManagementService.ManualGrade(3, 42, req)
	if err != nil || got.GradeID != 10 {
		t.Fatalf("retry inserted/failed existing record: %#v %v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestManualGradeRejectsReusingKeyForChangedVerdicts(t *testing.T) {
	mock := newTaskTestDB(t)
	req := manualTestRequest()
	result, fingerprint, _ := buildManualPaperGrade(manualTestPaper(), req)
	encoded, _ := json.Marshal(manualPaperStoredResult{*result, req.RequestKey, fingerprint, 0})
	req.Items[0].Correct = manualBool(false)
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .*FROM `paper_exam`.*FOR UPDATE").WillReturnRows(manualPaperRows(paperSourceBank))
	mock.ExpectQuery("SELECT .*FROM `paper_grade`.*JSON_UNQUOTE").WillReturnRows(sqlmock.NewRows([]string{"id", "result_json"}).AddRow(10, string(encoded)))
	mock.ExpectRollback()
	if _, err := DefaultPaperManagementService.ManualGrade(3, 42, req); err == nil {
		t.Fatal("a changed payload must not overwrite or reuse the old key")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestManualGradeRejectsStaleAndActiveOrForeignPaper(t *testing.T) {
	for _, scenario := range []string{"foreign", "active", "stale"} {
		t.Run(scenario, func(t *testing.T) {
			mock := newTaskTestDB(t)
			mock.ExpectBegin()
			if scenario == "foreign" {
				mock.ExpectQuery("SELECT .*FROM `paper_exam`.*FOR UPDATE").WithArgs(int64(42), int64(4), 1).WillReturnRows(sqlmock.NewRows([]string{"id"}))
			} else {
				mock.ExpectQuery("SELECT .*FROM `paper_exam`.*FOR UPDATE").WillReturnRows(manualPaperRows(paperSourceBank))
				mock.ExpectQuery("SELECT .*FROM `paper_grade`.*JSON_UNQUOTE").WillReturnRows(sqlmock.NewRows([]string{"id"}))
				active := 0
				if scenario == "active" {
					active = 1
				}
				mock.ExpectQuery("SELECT count.*FROM `paper_grade_task`").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(active))
				if scenario == "stale" {
					mock.ExpectQuery("SELECT .*FROM `paper_grade`.*ORDER BY id DESC").WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(9, time.Now()))
				}
			}
			mock.ExpectRollback()
			userID := int64(3)
			if scenario == "foreign" {
				userID = 4
			}
			if _, err := DefaultPaperManagementService.ManualGrade(userID, 42, manualTestRequest()); err == nil {
				t.Fatal("unsafe manual save accepted")
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
