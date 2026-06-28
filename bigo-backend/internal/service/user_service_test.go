package service

import (
	"testing"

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
