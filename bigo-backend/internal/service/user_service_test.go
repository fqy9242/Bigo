package service

import (
	"testing"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

func TestBuildRadarItemsGroupsByNormalizedQuestionType(t *testing.T) {
	items := buildRadarItems([]statsQuestionTypeAggregate{
		{QuestionType: "single", Completed: 4, Correct: 3},
		{QuestionType: "单选题", Completed: 1, Correct: 1},
		{QuestionType: "judge", Completed: 2, Correct: 1},
	})

	if len(items) != 2 {
		t.Fatalf("expected 2 radar items, got %d", len(items))
	}
	if items[0].Subject != "单选题" || items[0].Score != 80 {
		t.Fatalf("expected single score 80, got %#v", items[0])
	}
	if items[1].Subject != "判断题" || items[1].Score != 50 {
		t.Fatalf("expected judge score 50, got %#v", items[1])
	}
}

func TestBuildStatsAnalysisTagsFlagsWeakQuestionType(t *testing.T) {
	tags := buildStatsAnalysisTags(10, 62.5, -20, []dto.StatsRadarItemVO{
		{Subject: "单选题", Score: 88},
		{Subject: "判断题", Score: 40},
	})

	if len(tags) != 3 {
		t.Fatalf("expected 3 tags, got %d", len(tags))
	}
	if tags[1].Type != "warning" || tags[2].Tag != "判断题 需要重点巩固" {
		t.Fatalf("unexpected tags: %#v", tags)
	}
}

func TestBuildStatsRecommendationSkipsEmptyBankState(t *testing.T) {
	recommendation := buildStatsRecommendation(nil)

	if recommendation.ActionUrl != "/banks" {
		t.Fatalf("expected banks action, got %s", recommendation.ActionUrl)
	}
}

func TestBuildStatsRecommendationUsesRemainingQuestions(t *testing.T) {
	recommendation := buildStatsRecommendation(&model.QuestionBank{
		ID:           12,
		Name:         "Spring Boot",
		StudiedCount: 3,
		TotalCount:   10,
	})

	if recommendation.Title != "Spring Boot" {
		t.Fatalf("expected bank title, got %s", recommendation.Title)
	}
	if recommendation.ActionUrl != "/bank_detail/12" {
		t.Fatalf("expected bank action, got %s", recommendation.ActionUrl)
	}
	if recommendation.Desc != "还有 7 题未完成，建议继续推进这个题库" {
		t.Fatalf("unexpected desc: %s", recommendation.Desc)
	}
}

func TestGrowthPercentHandlesNewActivity(t *testing.T) {
	if got := growthPercent(5, 0); got != 100 {
		t.Fatalf("expected new activity growth 100, got %d", got)
	}
	if got := growthPercent(6, 4); got != 50 {
		t.Fatalf("expected growth 50, got %d", got)
	}
}

func TestNormalizeStudyTimeDuration(t *testing.T) {
	for _, test := range []struct {
		input int
		want  int
	}{
		{input: -1, want: 0},
		{input: 0, want: 0},
		{input: 60, want: 60},
		{input: 121, want: 120},
	} {
		if got := normalizeStudyTimeDuration(test.input); got != test.want {
			t.Fatalf("normalizeStudyTimeDuration(%d) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestStudySecondsForDailyPrefersExactSeconds(t *testing.T) {
	if got := studySecondsForDaily(model.UserStudyDaily{StudySeconds: 95, StudyHours: 8}); got != 95 {
		t.Fatalf("expected exact seconds, got %d", got)
	}
	if got := studySecondsForDaily(model.UserStudyDaily{StudyHours: 0.5}); got != 1800 {
		t.Fatalf("expected legacy hours fallback, got %d", got)
	}
}

func TestCapStudyTimeDurationAvoidsCountingParallelTabsTwice(t *testing.T) {
	now := time.Date(2026, 10, 2, 12, 0, 0, 0, time.UTC)
	oneSecondAgo := now.Add(-time.Second)
	oneMinuteAgo := now.Add(-time.Minute)

	if got := capStudyTimeDuration(60, now, nil); got != 60 {
		t.Fatalf("expected first heartbeat to record 60 seconds, got %d", got)
	}
	if got := capStudyTimeDuration(60, now, &oneSecondAgo); got != 1 {
		t.Fatalf("expected overlapping tab heartbeat to record one second, got %d", got)
	}
	if got := capStudyTimeDuration(60, now, &oneMinuteAgo); got != 60 {
		t.Fatalf("expected regular heartbeat to record 60 seconds, got %d", got)
	}
}
