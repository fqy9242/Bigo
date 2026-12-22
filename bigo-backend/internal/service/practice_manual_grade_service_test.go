package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

func TestManualOpenPracticeDoesNotRequireAIOrTypedAnswer(t *testing.T) {
	for _, correct := range []bool{true, false} {
		calls := 0
		grader := func(context.Context, string, string, string, string) (int, bool, string, error) {
			calls++
			return 0, false, "", errors.New("AI must not be called")
		}
		result, err := resolvePracticeAnswer(context.Background(), model.QuestionItem{QuestionType: "open", CorrectAnswer: "参考答案"}, dto.SubmitQuestionRequest{GradingMethod: "manual", ManualCorrect: &correct}, grader)
		if err != nil || calls != 0 || result.Correct != correct || result.UserAnswer == "" || result.GradingMethod != "manual" || result.AIScore != nil || result.AIFeedback != "" {
			t.Fatalf("Offline manual result must be explicit and independent of AI: %+v %v calls=%d", result, err, calls)
		}
	}
}

func TestPracticeManualValidationAndAutomaticCompatibility(t *testing.T) {
	yes, no := true, false
	for _, req := range []dto.SubmitQuestionRequest{
		{GradingMethod: "manual"},
		{GradingMethod: "bogus", UserAnswer: "答案"},
		{ManualCorrect: &no, UserAnswer: "答案"},
	} {
		if _, err := resolvePracticeAnswer(context.Background(), model.QuestionItem{QuestionType: "open"}, req, nil); err == nil {
			t.Fatalf("Ambiguous grading request was accepted: %+v", req)
		}
	}
	if _, err := resolvePracticeAnswer(context.Background(), model.QuestionItem{QuestionType: "single"}, dto.SubmitQuestionRequest{GradingMethod: "manual", ManualCorrect: &yes}, nil); err == nil {
		t.Fatal("Objective questions must not accept a forged manual result")
	}
	result, err := resolvePracticeAnswer(context.Background(), model.QuestionItem{QuestionType: "single", CorrectAnswer: "A"}, dto.SubmitQuestionRequest{SelectedOption: "B", ClientCorrectFlag: &yes}, nil)
	if err != nil || result.Correct || result.GradingMethod != "automatic" {
		t.Fatal("Legacy correct flag must not bypass server-side objective grading")
	}
	calls := 0
	result, err = resolvePracticeAnswer(context.Background(), model.QuestionItem{QuestionType: "short_answer", CorrectAnswer: "参考"}, dto.SubmitQuestionRequest{UserAnswer: " 我的作答 "}, func(_ context.Context, _, answer, _, userAnswer string) (int, bool, string, error) {
		calls++
		if answer != "参考" || userAnswer != "我的作答" {
			t.Fatal("AI grading lost answer context")
		}
		return 79, false, "需要改进", nil
	})
	if err != nil || calls != 1 || result.AIScore == nil || *result.AIScore != 79 || result.Correct || result.GradingMethod != "ai" {
		t.Fatalf("Existing AI grading changed: %+v %v", result, err)
	}
}

func TestManualSubmissionReachesTransactionalHistoryWrite(t *testing.T) {
	for _, correct := range []bool{true, false} {
		t.Run(map[bool]string{true: "correct", false: "wrong"}[correct], func(t *testing.T) {
			mock := newTaskTestDB(t)
			mock.ExpectQuery("SELECT .*FROM `question_bank`").WillReturnRows(sqlmock.NewRows([]string{"id", "owner_user_id"}).AddRow(6, 3))
			mock.ExpectQuery("SELECT .*FROM `question_item`").WillReturnRows(sqlmock.NewRows([]string{"id", "bank_id", "question_type", "correct_answer"}).AddRow(11, 6, "open", "参考答案"))
			mock.ExpectQuery("SELECT .*FROM `user_question_progress`").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "bank_id", "question_id", "completed"}).AddRow(8, 3, 6, 11, true))
			mock.ExpectQuery("SELECT count.*FROM `user_wrong_question_bookmark`").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
			mock.ExpectBegin()
			mock.ExpectExec("UPDATE `user_question_progress`").WillReturnResult(sqlmock.NewResult(0, 1))
			saveErr := errors.New("test-history-write-failed")
			mock.ExpectExec("INSERT INTO `user_question_answer_record`.*grading_method").WillReturnError(saveErr)
			mock.ExpectRollback()
			// Cancelled AI context cannot prevent an explicit manual result.
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			_, err := (&BankService{}).SubmitQuestion(ctx, 3, 6, 11, dto.SubmitQuestionRequest{GradingMethod: "manual", ManualCorrect: &correct})
			if err == nil || !strings.Contains(err.Error(), saveErr.Error()) {
				t.Fatalf("Manual submission did not reach the real history transaction: %v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestPracticeRollsBackHistoryWhenWrongBookSyncFails(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT .*FROM `question_bank`").WillReturnRows(sqlmock.NewRows([]string{"id", "owner_user_id"}).AddRow(6, 3))
	mock.ExpectQuery("SELECT .*FROM `question_item`").WillReturnRows(sqlmock.NewRows([]string{"id", "bank_id", "question_type"}).AddRow(11, 6, "open"))
	mock.ExpectQuery("SELECT .*FROM `user_question_progress`").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "bank_id", "question_id", "completed"}).AddRow(8, 3, 6, 11, true))
	mock.ExpectQuery("SELECT count.*FROM `user_wrong_question_bookmark`").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE `user_question_progress`").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO `user_question_answer_record`").WillReturnResult(sqlmock.NewResult(12, 1))
	mock.ExpectQuery("SELECT .*FROM `daily_question_assignment`").WillReturnRows(sqlmock.NewRows([]string{"id"}))
	syncErr := errors.New("test-wrong-book-sync-failed")
	mock.ExpectQuery("SELECT .*FROM `wrong_book_item`").WillReturnError(syncErr)
	mock.ExpectRollback()
	correct := true
	result, err := (&BankService{}).SubmitQuestion(context.Background(), 3, 6, 11, dto.SubmitQuestionRequest{GradingMethod: "manual", ManualCorrect: &correct})
	if result != nil || !errors.Is(err, syncErr) {
		t.Fatalf("A failed sync must roll back the entire submission, not commit history first: %+v %v", result, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestManualPracticePersistsHistoryReviewAndStatsTogether(t *testing.T) {
	for _, questionType := range []string{"open", "blank"} {
		for _, correct := range []bool{false, true} {
			t.Run(questionType+"_"+map[bool]string{true: "correct", false: "wrong"}[correct], func(t *testing.T) {
				mock := newTaskTestDB(t)
				mock.ExpectQuery("SELECT .*FROM `question_bank`").WillReturnRows(sqlmock.NewRows([]string{"id", "owner_user_id"}).AddRow(6, 3))
				mock.ExpectQuery("SELECT .*FROM `question_item`").WillReturnRows(sqlmock.NewRows([]string{"id", "bank_id", "question_type", "correct_answer"}).AddRow(11, 6, questionType, "参考答案"))
				mock.ExpectQuery("SELECT .*FROM `user_question_progress`").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "bank_id", "question_id", "completed"}).AddRow(8, 3, 6, 11, true))
				mock.ExpectQuery("SELECT count.*FROM `user_wrong_question_bookmark`").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
				mock.ExpectBegin()
				mock.ExpectExec("UPDATE `user_question_progress`").WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec("INSERT INTO `user_question_answer_record`.*grading_method").WillReturnResult(sqlmock.NewResult(12, 1))
				mock.ExpectQuery("SELECT .*FROM `daily_question_assignment`").WillReturnRows(sqlmock.NewRows([]string{"id"}))
				if !correct {
					mock.ExpectQuery("SELECT .*FROM `wrong_book`").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id"}).AddRow(4, 3))
					mock.ExpectQuery("SELECT .*FROM `wrong_book_item`").WillReturnRows(sqlmock.NewRows([]string{"id", "wrong_book_id", "user_id"}).AddRow(22, 4, 3))
					mock.ExpectExec("UPDATE `wrong_book_item`").WillReturnResult(sqlmock.NewResult(0, 1))
					mock.ExpectExec("UPDATE wrong_book_item SET created_at").WillReturnResult(sqlmock.NewResult(0, 1))
				}
				mock.ExpectQuery("SELECT .*FROM `wrong_book_item`").WillReturnRows(sqlmock.NewRows([]string{"id", "wrong_book_id", "user_id", "review_stage"}).AddRow(22, 4, 3, 0))
				mock.ExpectQuery("SELECT .*FROM `wrong_book`").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "reminder_enabled", "reminder_days_json"}).AddRow(4, 3, true, "[1,7,14,30]"))
				mock.ExpectExec("UPDATE `wrong_book_item`").WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectQuery("SELECT .*FROM `user_study_daily`").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "questions_count"}).AddRow(5, 3, 1))
				for i := 0; i < 3; i++ {
					mock.ExpectQuery("SELECT COUNT.*FROM `user_question_progress`").WillReturnRows(sqlmock.NewRows([]string{"completed", "correct"}).AddRow(1, 1))
				}
				mock.ExpectQuery("SELECT COUNT.*FROM `user_study_daily`").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
				mock.ExpectQuery("SELECT .*FROM `user_study_daily`").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "questions_count"}).AddRow(5, 3, 1))
				mock.ExpectExec("UPDATE `user_study_daily`").WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectExec("UPDATE `user_account`").WillReturnResult(sqlmock.NewResult(0, 1))
				mock.ExpectCommit()
				result, err := (&BankService{}).SubmitQuestion(context.Background(), 3, 6, 11, dto.SubmitQuestionRequest{GradingMethod: "manual", ManualCorrect: &correct})
				if err != nil || result == nil || result.Correct != correct || result.AIScore != nil || result.GradingMethod != "manual" || result.Record == nil || result.Record.ID != 12 || result.Record.GradingMethod != "manual" {
					t.Fatalf("Manual submission did not persist the complete learning result: %+v %v", result, err)
				}
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
