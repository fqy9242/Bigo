package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/schema"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

func memoryTestTime() time.Time {
	return time.Date(2028, 2, 28, 16, 5, 0, 0, time.UTC) // 2/29 00:05 in Beijing
}

func TestMemoryCardSchedule(t *testing.T) {
	card := model.MemoryCard{IntervalsJSON: "[3,7,14,30]", RetryDays: 1, NextReviewDate: "2027-12-12", Revision: 1}
	now := memoryTestTime()
	for i, want := range []int{3, 7, 14, 30, 30, 1, 3, 1, 1, 3} {
		mastered := want != 1
		if err := applyMemoryReview(&card, mastered, now); err != nil {
			t.Fatal(err)
		}
		today := now.In(userStudyLocation)
		if card.LastReviewDate != today.Format(time.DateOnly) || card.NextReviewDate != today.AddDate(0, 0, want).Format(time.DateOnly) ||
			card.ReviewCount != i+1 || card.Revision != int64(i+2) || (!mastered && card.Streak != 0) {
			t.Fatalf("wrong interval or progress for review %d: %+v", i, card)
		}
		if i == 0 && card.NextReviewDate != "2028-03-03" {
			t.Fatal("overdue schedule should use actual local review day")
		}
		prev := card
		if err := applyMemoryReview(&card, true, now); err == nil || card != prev {
			t.Fatal("accepted an early/duplicate review")
		}
		now = now.AddDate(0, 0, want)
	}
	card = model.MemoryCard{IntervalsJSON: "[6,12]", RetryDays: 2, NextReviewDate: "2028-02-29", Revision: 1}
	if err := applyMemoryReview(&card, false, memoryTestTime()); err != nil || card.NextReviewDate != "2028-03-02" {
		t.Fatal("custom retry interval ignored")
	}
	if err := applyMemoryReview(&card, true, memoryTestTime().AddDate(0, 0, 2)); err != nil || card.NextReviewDate != "2028-03-08" {
		t.Fatal("custom mastered interval ignored")
	}
}

func TestMemoryCardValidation(t *testing.T) {
	req := dto.SaveMemoryCardRequest{Question: "  cot 的原函数  ", Answer: " 常数 ", Topic: " 高数 "}
	if err := validateMemoryDraft(&req, "2028-02-29"); err != nil || req.NextReviewDate != "2028-02-29" || req.Question != "cot 的原函数" || req.RetryDays != 1 || len(req.Intervals) != 4 || req.Answer != "常数" || req.Topic != "高数" {
		t.Fatal(req, err)
	}
	for _, change := range []func(*dto.SaveMemoryCardRequest){
		func(r *dto.SaveMemoryCardRequest) { r.Question = " " },
		func(r *dto.SaveMemoryCardRequest) { r.Question = strings.Repeat("字", 2001) },
		func(r *dto.SaveMemoryCardRequest) { r.Answer = strings.Repeat("字", 6001) },
		func(r *dto.SaveMemoryCardRequest) { r.Topic = strings.Repeat("字", 41) },
		func(r *dto.SaveMemoryCardRequest) { r.Intervals = []int{} },
		func(r *dto.SaveMemoryCardRequest) { r.Intervals = []int{3, 2} },
		func(r *dto.SaveMemoryCardRequest) { r.Intervals = []int{5, 5} },
		func(r *dto.SaveMemoryCardRequest) { r.Intervals = []int{366} },
		func(r *dto.SaveMemoryCardRequest) { r.Intervals = []int{1, 3} },
		func(r *dto.SaveMemoryCardRequest) { r.RetryDays = 0 },
		func(r *dto.SaveMemoryCardRequest) { r.NextReviewDate = "2027-02-29" },
	} {
		bad := req
		change(&bad)
		if err := validateMemoryDraft(&bad, "2028-02-29"); err == nil {
			t.Fatalf("invalid input %+v", bad)
		}
	}
}

func TestMemoryCardAutoFillOnlyBlank(t *testing.T) {
	mock := newTaskTestDB(t)
	calls := 0
	const answer = `$\ln|\sin x|+C$`
	s := MemoryCardService{now: memoryTestTime, generate: func(_ context.Context, q string) (string, error) {
		calls++
		if q != "cot 的原函数" {
			t.Fatal("unrelated content in AI input", q)
		}
		return answer, nil
	}}
	for i, manual := range []string{" 手动写的答案 ", " \n "} {
		var expected string
		if i == 0 {
			expected = "手动写的答案"
		} else {
			expected = answer
		}
		mock.ExpectBegin()
		mock.ExpectExec("INSERT INTO .memory_card.").WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), nil, int64(7), "cot 的原函数", expected, i == 1, "数学", "[3,7,14,30]", 1, "2028-02-29", "", 0, 0, int64(1)).WillReturnResult(sqlmock.NewResult(5, 1))
		mock.ExpectCommit()
		got, err := s.Save(context.Background(), 7, 0, dto.SaveMemoryCardRequest{Question: "cot 的原函数", Answer: manual, Topic: "数学"})
		if err != nil || got.AIAnswer != (i == 1) || got.Answer != expected || got.MasteredAfter != 3 || calls != i || got.ID != 5 {
			t.Fatalf("wrong answer mode: %+v %v calls=%d, mock=%v", got, err, calls, mock.ExpectationsWereMet())
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestMemoryCardNoEmptyWritesOrForeignGeneration(t *testing.T) {
	mock := newTaskTestDB(t)
	req := dto.SaveMemoryCardRequest{Question: "cot 的原函数", Revision: 1, NextReviewDate: "2028-02-29"}
	s := MemoryCardService{now: memoryTestTime, generate: func(context.Context, string) (string, error) { t.Fatal("invalid input reached AI"); return "", nil }}
	mock.ExpectQuery("SELECT .*FROM .memory_card. WHERE .*id = .* AND user_id = .* AND revision = .*deleted_at.*IS NULL").WithArgs(99, 7, 1, 1).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	if _, err := s.Save(context.Background(), 7, 99, req); !errors.Is(err, ErrMemoryCardConflict) {
		t.Fatal(err)
	}
	if _, err := s.Save(context.Background(), 0, 0, dto.SaveMemoryCardRequest{Question: "other"}); err == nil {
		t.Fatal("anonymous save")
	}
	if _, err := s.Save(context.Background(), 7, 0, dto.SaveMemoryCardRequest{Question: " "}); err == nil {
		t.Fatal("blank question")
	}
	for _, output := range []string{"", "\n ", "[NEED_CONTEXT]", strings.Repeat("x", 6001), "error"} {
		s.generate = func(context.Context, string) (string, error) {
			if output == "error" {
				return "", errors.New("upstream credential detail")
			}
			return output, nil
		}
		if _, err := s.Save(context.Background(), 7, 0, dto.SaveMemoryCardRequest{Question: "test"}); !errors.Is(err, ErrMemoryCardAI) {
			t.Fatalf("bad answer saved or upstream error exposed: %v", err)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestMemoryReviewOwnershipAndRevision(t *testing.T) {
	s := MemoryCardService{now: memoryTestTime}
	mock := newTaskTestDB(t)
	if _, err := s.Review(7, 12, dto.ReviewMemoryCardRequest{Revision: 1}); err == nil {
		t.Fatal("missing self assessment")
	}
	for _, n := range []int64{1, 0} {
		mock.ExpectQuery("SELECT .*FROM .memory_card. WHERE .*id = .* AND user_id = .* AND revision = .*deleted_at.*IS NULL").
			WithArgs(12, 7, 1, 1).
			WillReturnRows(sqlmock.NewRows([]string{"id", "user_id", "revision", "intervals_json", "retry_days", "next_review_date", "streak", "review_count"}).
				AddRow(12, 7, 1, "[3,7,14,30]", 1, "2028-02-20", 3, 4))
		mock.ExpectBegin()
		mock.ExpectExec("UPDATE .memory_card. SET .*next_review_date.*streak.*revision.* WHERE .*id = .* AND user_id = .* AND revision = .*deleted_at.*IS NULL").
			WithArgs(sqlmock.AnyArg(), "2028-03-01", "2028-02-29", 0, 5, 2, 12, 7, 1).WillReturnResult(sqlmock.NewResult(0, n))
		mock.ExpectCommit()
		no := false
		out, err := s.Review(7, 12, dto.ReviewMemoryCardRequest{Revision: 1, Mastered: &no})
		if (n == 1 && (err != nil || out.NextReviewDate != "2028-03-01" || out.Streak != 0 || out.MasteredAfter != 3)) || (n == 0 && !errors.Is(err, ErrMemoryCardConflict)) {
			t.Fatalf("review update: %v %v %v", err, out, mock.ExpectationsWereMet())
		}
	}
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE .memory_card. SET .deleted_at.=.*WHERE .*id = .* AND user_id = .* AND revision = .*deleted_at.*IS NULL").WithArgs(sqlmock.AnyArg(), 12, 8, 1).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectCommit()
	if err := s.Delete(8, 12, 1); !errors.Is(err, ErrMemoryCardConflict) {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestMemoryCardDueAndSummary(t *testing.T) {
	s := MemoryCardService{now: memoryTestTime}
	mock := newTaskTestDB(t)
	mock.ExpectQuery("SELECT COUNT.*next_review_date <= .*last_review_date = .* FROM .memory_card. WHERE user_id = .*deleted_at.*IS NULL").
		WithArgs("2028-02-29", "2028-02-29", 7).
		WillReturnRows(sqlmock.NewRows([]string{"total", "due", "reviewed_today", "next_date"}).AddRow(19, 13, 2, "2028-01-30"))
	mock.ExpectQuery("SELECT .*FROM .memory_card. WHERE user_id = .* AND next_review_date <= .*deleted_at.*IS NULL ORDER BY next_review_date ASC, id ASC LIMIT .* OFFSET").
		WithArgs(7, "2028-02-29", 12, 12).WillReturnRows(sqlmock.NewRows([]string{"id", "intervals_json", "retry_days", "next_review_date"}).
		AddRow(99, "[3,7,14,30]", 1, "2028-02-29"))
	res, err := s.List(7, "due", "", 2)
	if err != nil || res.Summary.Due != 13 || res.Summary.ReviewedToday != 2 || res.Matched != 13 || len(res.Items) != 1 || res.Items[0].ID != 99 {
		t.Fatalf("summary/due: %+v %v %v", res, err, mock.ExpectationsWereMet())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

type memoryModel struct {
	llms.Model
	t *testing.T
}

func (m memoryModel) GenerateContent(ctx context.Context, msgs []llms.MessageContent, _ ...llms.CallOption) (*llms.ContentResponse, error) {
	if _, ok := ctx.Deadline(); !ok || len(msgs) != 2 || msgs[0].Role != schema.ChatMessageTypeSystem || msgs[1].Role != schema.ChatMessageTypeHuman ||
		msgs[1].Parts[0].(llms.TextContent).Text != "cot 的原函数" || !strings.Contains(msgs[0].Parts[0].(llms.TextContent).Text, "LaTeX") {
		m.t.Fatal("unexpected model request")
	}
	return &llms.ContentResponse{Choices: []*llms.ContentChoice{{Content: `$\ln|\sin x|+C$`}}}, nil
}

func TestMemoryCardIsolatedModel(t *testing.T) {
	prev := DefaultAiService
	DefaultAiService = &AiService{chatLLM: memoryModel{t: t}, chatModel: "local-mock"}
	t.Cleanup(func() { DefaultAiService = prev })
	got, err := generateMemoryAnswer(context.Background(), "cot 的原函数")
	if err != nil || got != `$\ln|\sin x|+C$` {
		t.Fatal(got, err)
	}
}
