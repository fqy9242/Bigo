package service

import (
	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"errors"
	"github.com/DATA-DOG/go-sqlmock"
	"testing"
	"time"
)

func TestDeleteAllPapersIsOwnedAtomicAndIncludesAllPages(t *testing.T) {
	for _, fail := range []bool{false, true} {
		mock := newTaskTestDB(t)
		mock.ExpectBegin()
		mock.ExpectQuery("SELECT .*FROM `paper_exam` WHERE user_id = .*ORDER BY id FOR UPDATE").WithArgs(int64(3)).WillReturnRows(sqlmock.NewRows([]string{"id", "user_id"}).AddRow(42, 3).AddRow(43, 3))
		mock.ExpectQuery("SELECT count.*FROM `paper_grade_task`").WithArgs(int64(3), int64(42), int64(43), gradeTaskQueued, gradeTaskRunning).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
		mock.ExpectExec("UPDATE `paper_grade_image`.*user_id.*grade_id IN").WillReturnResult(sqlmock.NewResult(0, 3))
		mock.ExpectExec("UPDATE `paper_grade_task`.*user_id.*paper_id IN").WillReturnResult(sqlmock.NewResult(0, 2))
		if fail {
			mock.ExpectExec("UPDATE `paper_grade`").WillReturnError(errors.New("fixture failure"))
			mock.ExpectRollback()
		} else {
			mock.ExpectExec("UPDATE `paper_grade`.*user_id.*paper_id IN").WillReturnResult(sqlmock.NewResult(0, 2))
			mock.ExpectExec("UPDATE `paper_exam`.*user_id.*id IN").WillReturnResult(sqlmock.NewResult(0, 2))
			mock.ExpectCommit()
		}
		result, err := (&PaperManagementService{}).DeleteAll(3)
		if fail {
			if err == nil || result != nil {
				t.Fatal("partial delete accepted")
			}
		} else if err != nil || result.DeletedCount != 2 {
			t.Fatalf("%+v %v", result, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDismissedWrongQuestionPreservesAnswerButHidesFromWrongPractice(t *testing.T) {
	wrong := false
	progress := model.UserQuestionProgress{ID: 3, Completed: true, CorrectFlag: &wrong, WrongBookDismissed: true}
	vo := dto.BankQuestionVO{}
	applyQuestionProgress(&vo, model.QuestionItem{}, progress, true)
	if !vo.Completed || vo.Correct == nil || *vo.Correct || vo.InWrongBook {
		t.Fatal("clearing must preserve the real answer result and suppress the wrong-book entry")
	}
	markQuestionManuallyWrong(&progress, 3, model.QuestionItem{ID: 11, BankID: 6})
	if progress.WrongBookDismissed {
		t.Fatal("explicitly adding the question again must clear dismissal")
	}
}
func TestDeleteAllPapersEmptyAndBusy(t *testing.T) {
	for _, busy := range []bool{false, true} {
		mock := newTaskTestDB(t)
		mock.ExpectBegin()
		rows := sqlmock.NewRows([]string{"id", "user_id"})
		if busy {
			rows.AddRow(42, 3)
		}
		mock.ExpectQuery("SELECT .*FROM `paper_exam`").WithArgs(int64(3)).WillReturnRows(rows)
		if busy {
			mock.ExpectQuery("SELECT count.*FROM `paper_grade_task`").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			mock.ExpectRollback()
		} else {
			mock.ExpectCommit()
		}
		result, err := (&PaperManagementService{}).DeleteAll(3)
		if busy {
			if err == nil {
				t.Fatal("running grading was deleted")
			}
		} else if err != nil || result.DeletedCount != 0 {
			t.Fatalf("%+v %v", result, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := (&PaperManagementService{}).DeleteAll(0); err == nil {
		t.Fatal("missing user accepted")
	}
}
func TestClearWrongItemsPreservesBooksAndReminders(t *testing.T) {
	for _, bookID := range []int64{0, 4} {
		mock := newTaskTestDB(t)
		mock.ExpectBegin()
		rows := sqlmock.NewRows([]string{"id", "user_id"}).AddRow(4, 3)
		if bookID == 0 {
			rows.AddRow(7, 3)
		}
		mock.ExpectQuery("SELECT .*FROM `wrong_book`.*FOR UPDATE").WillReturnRows(rows)
		mock.ExpectQuery("SELECT `question_id` FROM `wrong_book_item`").WillReturnRows(sqlmock.NewRows([]string{"question_id"}).AddRow(11))
		mock.ExpectExec("UPDATE `wrong_book_item`.*wrong_book_id IN").WillReturnResult(sqlmock.NewResult(0, 5))
		mock.ExpectExec("UPDATE `user_question_progress` SET `wrong_book_dismissed`").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec("UPDATE `user_wrong_question_bookmark`").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec("UPDATE `wrong_book` SET `cleared_at`.*id IN.*user_id").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		result, err := (&WrongBookService{}).ClearItems(3, bookID)
		if err != nil || result.DeletedCount != 5 {
			t.Fatalf("%+v %v", result, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	}
}
func TestClearWrongItemsRejectsOtherUserBook(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT .*FROM `wrong_book`").WithArgs(int64(3), int64(99)).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectRollback()
	if _, err := (&WrongBookService{}).ClearItems(3, 99); err == nil {
		t.Fatal("other user's collection accepted")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
func TestClearedWrongItemsDoNotReappearFromLegacyProgress(t *testing.T) {
	mock := newTaskTestDB(t)
	now := time.Now()
	mock.ExpectQuery("SELECT `question_id` FROM `wrong_book_item` WHERE user_id = . AND wrong_book_id <> . AND question_id IS NOT NULL$").WithArgs(int64(3), int64(4)).WillReturnRows(sqlmock.NewRows([]string{"question_id"}))
	mock.ExpectQuery("SELECT .*FROM `user_question_progress`.*updated_at >").WithArgs(int64(3), true, false, false, now).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectQuery("SELECT .*FROM `user_wrong_question_bookmark`.*updated_at >").WithArgs(int64(3), now).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	if err := (&WrongBookService{}).syncLegacyItems(3, &model.WrongBook{ID: 4, UserID: 3, ClearedAt: &now}); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
