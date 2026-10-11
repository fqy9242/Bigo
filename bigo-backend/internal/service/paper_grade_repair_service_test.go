package service

import (
	"testing"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

func TestOldGradeRepairDoesNotOverwriteLaterBookReview(t *testing.T) {
	now := time.Now()
	wrong := false
	grade := model.PaperGrade{BaseEntity: model.BaseEntity{CreatedAt: now}}
	correction := dto.PaperGradeQuestionVO{Correct: true}
	item := model.WrongBookItem{BaseEntity: model.BaseEntity{CreatedAt: now.Add(-time.Hour)}, LastReviewedAt: &now, LastResult: &wrong}
	if !canRepairWrongBookGradeReview(item, grade, correction) {
		t.Fatal("the original false-negative review should be repairable")
	}
	later := now.Add(24 * time.Hour)
	item.LastReviewedAt = &later
	if canRepairWrongBookGradeReview(item, grade, correction) {
		t.Fatal("a later review must not be replayed or overwritten")
	}
	item.LastReviewedAt = &now
	item.CreatedAt = later
	if canRepairWrongBookGradeReview(item, grade, correction) {
		t.Fatal("a subsequent reimport must not be overwritten")
	}
}
