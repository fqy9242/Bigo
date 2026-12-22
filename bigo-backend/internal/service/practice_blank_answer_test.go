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

func TestBlankPracticeManualMarkingDoesNotCallAI(t *testing.T) {
	for _, correct := range []bool{false, true} {
		calls := 0
		result, err := resolvePracticeAnswer(context.Background(), model.QuestionItem{
			QuestionType: "blank", QuestionTitle: "求 $y'$ 和 $y''$", CorrectAnswer: "参考公式",
		}, dto.SubmitQuestionRequest{GradingMethod: "manual", ManualCorrect: &correct},
			func(context.Context, string, string, string, string) (int, bool, string, error) {
				calls++
				return 0, false, "", errors.New("must not call AI")
			})
		if err != nil || calls != 0 || result.Correct != correct || result.GradingMethod != "manual" || result.UserAnswer == "" || result.AIScore != nil {
			t.Fatalf("paper-based blank answers must support explicit manual results: %+v err=%v calls=%d", result, err, calls)
		}
	}
}

func TestBlankPracticeExplicitAIGradesOrderedMathAnswers(t *testing.T) {
	answer := "### 第 1 空\n$a/(1+ax)$\n\n### 第 2 空\n$-a^2/(1+ax)^2$"
	calls := 0
	result, err := resolvePracticeAnswer(context.Background(), model.QuestionItem{
		QuestionType: "blank", QuestionTitle: "设 $y=\\ln(1+ax)$，求导数。",
		CorrectAnswer: `$\dfrac{a}{1+ax}$；$-\dfrac{a^2}{(1+ax)^2}$`,
	}, dto.SubmitQuestionRequest{GradingMethod: "ai", UserAnswer: answer},
		func(_ context.Context, title, reference, _, userAnswer string) (int, bool, string, error) {
			calls++
			if !strings.Contains(title, "填空") || !strings.Contains(title, "等价") || !strings.Contains(reference, `\dfrac`) || userAnswer != answer {
				t.Fatal("blank AI grading must keep the full reference, each slot and equivalence instructions")
			}
			return 100, true, "各空正确", nil
		})
	if err != nil || calls != 1 || !result.Correct || result.AIScore == nil || *result.AIScore != 100 || result.GradingMethod != "ai" {
		t.Fatalf("equivalent math answers must reach the explicit AI route: %+v err=%v calls=%d", result, err, calls)
	}
}

func TestBlankPracticeFormattingDoesNotProduceFalseWrongResults(t *testing.T) {
	item := model.QuestionItem{QuestionType: "blank", QuestionTitle: "求 $y'$", CorrectAnswer: `$\dfrac{a}{1+ax}$`}
	result, err := resolvePracticeAnswer(context.Background(), item, dto.SubmitQuestionRequest{UserAnswer: `\(\frac{a}{1+ax}\)`}, nil)
	if err != nil || !result.Correct {
		t.Fatalf("display delimiters and fraction sizing do not change an answer: %+v %v", result, err)
	}
	result, err = resolvePracticeAnswer(context.Background(), item, dto.SubmitQuestionRequest{UserAnswer: `a/(1+ax)`}, nil)
	if err == nil || result.Correct {
		t.Fatal("unverified formula equivalence must request AI/manual checking rather than record an automatic wrong answer")
	}
	plain, err := resolvePracticeAnswer(context.Background(), model.QuestionItem{QuestionType: "blank", CorrectAnswer: "FIFO"}, dto.SubmitQuestionRequest{UserAnswer: "fifo"}, nil)
	if err != nil || !plain.Correct || plain.GradingMethod != "automatic" {
		t.Fatal("ordinary text blanks must retain free automatic comparison")
	}
}

func TestBlankPracticeAIErrorKeepsSubmissionUnresolved(t *testing.T) {
	_, err := resolvePracticeAnswer(context.Background(), model.QuestionItem{QuestionType: "blank"},
		dto.SubmitQuestionRequest{GradingMethod: "ai", UserAnswer: "![手写作答](https://example.com/answer.png)"},
		func(context.Context, string, string, string, string) (int, bool, string, error) {
			return 0, false, "", errors.New("test timeout")
		})
	if err == nil || !strings.Contains(err.Error(), "test timeout") {
		t.Fatal("a failed blank AI request must not be turned into a scored wrong answer")
	}
}

func TestBlankPracticeManualSubmissionReachesHistoryTransaction(t *testing.T) {
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT .*FROM `question_bank`").WillReturnRows(sqlmock.NewRows([]string{"id", "owner_user_id"}).AddRow(6, 3))
	mock.ExpectQuery("SELECT .*FROM `question_item`").WillReturnRows(sqlmock.NewRows([]string{"id", "bank_id", "question_type", "correct_answer"}).AddRow(11, 6, "blank", "参考公式"))
	mock.ExpectQuery("SELECT .*FROM `user_question_progress`").WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "bank_id", "question_id", "completed"}).AddRow(8, 3, 6, 11, true))
	mock.ExpectQuery("SELECT count.*FROM `user_wrong_question_bookmark`").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE `user_question_progress`").WillReturnResult(sqlmock.NewResult(0, 1))
	saveError := errors.New("blank-history-write-failed")
	mock.ExpectExec("INSERT INTO `user_question_answer_record`.*grading_method").WillReturnError(saveError)
	mock.ExpectRollback()
	correct := false
	_, err := (&BankService{}).SubmitQuestion(context.Background(), 3, 6, 11, dto.SubmitQuestionRequest{GradingMethod: "manual", ManualCorrect: &correct})
	if !errors.Is(err, saveError) {
		t.Fatalf("blank manual marking must reach the shared atomic history write: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
