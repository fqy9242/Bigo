package service

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"bigo-backend-go/internal/model/dto"
)

func TestQuestionQuickEditRejectsNonOwnerEvenForPublicBank(t *testing.T) {
	mock := newTaskTestDB(t)
	// Use the existing write service, not the public/readable-bank permission.
	mock.ExpectQuery("SELECT .*FROM `question_bank`.*owner_user_id").
		WithArgs(int64(6), int64(2), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "owner_user_id", "is_public"}))
	result, err := (&BankService{}).UpdateQuestion(2, 6, 11, dto.UpdateQuestionRequest{Title: "题干", Type: "single", Answer: "D"})
	if err == nil || result != nil {
		t.Fatal("a readable public bank must not grant question editing to a non-owner")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestQuestionQuickEditPersistsOwnerAnswerAndClearsStaleAIExplanation(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT .*FROM `question_bank`.*owner_user_id").
		WithArgs(int64(6), int64(3), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "owner_user_id"}).AddRow(6, 3))
	mock.ExpectQuery("SELECT .*FROM `question_item`").WithArgs(int64(11), int64(6), 1).
		WillReturnRows(sqlmock.NewRows([]string{"id", "bank_id", "correct_answer", "ai_explanation"}).AddRow(11, 6, "A", "stale"))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE `question_item`").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	result, err := (&BankService{}).UpdateQuestion(3, 6, 11, dto.UpdateQuestionRequest{
		Title: "原题", Type: "single", Chapter: "第一章", Options: []string{"甲", "乙", "丙", "丁"}, Answer: "D", Analysis: "修正解析",
	})
	if err != nil || result == nil || result.Answer != "D" || result.Analysis != "修正解析" || result.Chapter != "第一章" || result.AIExplanation != "" {
		t.Fatalf("owner edit must persist the new content without an obsolete AI explanation: %#v %v", result, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
