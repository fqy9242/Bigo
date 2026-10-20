package service

import (
	"encoding/json"
	"math"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

func recalculateStoredObjectivePaperResult(result *dto.PaperGradeResultVO) bool {
	// A user's explicit verdict is authoritative, not OCR to be reinterpreted.
	if result.GradingMethod == paperGradingManual {
		return false
	}
	if !normalizeStoredObjectivePaperFeedback(result.Items) {
		return false
	}
	result.EarnedScore = 0
	for _, item := range result.Items {
		result.EarnedScore += item.AwardedScore
	}
	result.EarnedScore = roundPaperScore(result.EarnedScore)
	result.Percentage = 0
	if result.TotalScore > 0 {
		result.Percentage = roundPaperScore(result.EarnedScore / result.TotalScore * 100)
	}
	result.Summary = buildPaperGradeSummary(result.Items, result.Percentage)
	return true
}

// Repairs deterministic format-comparison mistakes without calling an AI or
// changing handwritten recognition. Re-running this scan is a no-op.
func RepairStoredObjectivePaperGrades() (int, error) {
	updated := 0
	afterID := int64(0)
	for {
		var grades []model.PaperGrade
		if err := repository.DB.Where("id > ?", afterID).Order("id ASC").Limit(100).Find(&grades).Error; err != nil {
			return updated, err
		}
		if len(grades) == 0 {
			return updated, nil
		}
		for _, grade := range grades {
			afterID = grade.ID
			var result dto.PaperGradeResultVO
			if json.Unmarshal([]byte(grade.ResultJSON), &result) != nil || !recalculateStoredObjectivePaperResult(&result) {
				continue
			}
			encoded, err := json.Marshal(result)
			if err != nil {
				return updated, err
			}
			err = repository.DB.Transaction(func(tx *gorm.DB) error {
				change := tx.Model(&model.PaperGrade{}).Where("id = ? AND result_json = ?", grade.ID, grade.ResultJSON).
					Updates(map[string]interface{}{"result_json": string(encoded), "earned_score": result.EarnedScore,
						"percentage": result.Percentage, "summary": result.Summary})
				if change.Error != nil || change.RowsAffected == 0 {
					return change.Error
				}
				if err := repairLatestWrongBookGradeSchedule(tx, grade, result.Items); err != nil {
					return err
				}
				updated++
				return nil
			})
			if err != nil {
				return updated, err
			}
		}
	}
}

func repairLatestWrongBookGradeSchedule(tx *gorm.DB, grade model.PaperGrade, nextItems []dto.PaperGradeQuestionVO) error {
	var paper model.PaperExam
	if err := tx.Where("id = ? AND user_id = ?", grade.PaperID, grade.UserID).First(&paper).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}
	if paper.SourceType != paperSourceWrongBook {
		return nil
	}
	var newer int64
	if err := tx.Model(&model.PaperGrade{}).Where("paper_id = ? AND user_id = ? AND id > ?", grade.PaperID, grade.UserID, grade.ID).Count(&newer).Error; err != nil {
		return err
	}
	if newer != 0 {
		return nil
	} // Never replay an older review over a later one.
	var book model.WrongBook
	if err := tx.Where("id = ? AND user_id = ?", paper.SourceID, grade.UserID).First(&book).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}
	changed := changedReliablePaperGradeItems(grade.ResultJSON, nextItems)
	if len(changed) == 0 {
		return nil
	}
	var items []model.WrongBookItem
	if err := wrongBookItemsForOwnedBook(tx, book).Clauses(clause.Locking{Strength: "UPDATE"}).Find(&items).Error; err != nil {
		return err
	}
	for _, correction := range changed {
		for _, index := range wrongBookReviewTargetIndexes(items, correction.QuestionID) {
			item := &items[index]
			if !canRepairWrongBookGradeReview(*item, grade, correction) {
				continue
			}
			reviewedAt := *item.LastReviewedAt
			applyWrongBookReviewResult(item, book, true, reviewedAt)
			if err := tx.Save(item).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func canRepairWrongBookGradeReview(item model.WrongBookItem, grade model.PaperGrade, correction dto.PaperGradeQuestionVO) bool {
	// The old false-negative and the book's last review must be the same event.
	// A subsequent manual review/move/import must never be overwritten.
	if !correction.Correct || item.LastReviewedAt == nil || item.LastResult == nil || *item.LastResult {
		return false
	}
	return math.Abs(item.LastReviewedAt.Sub(grade.CreatedAt).Seconds()) <= 3 &&
		!item.CreatedAt.After(grade.CreatedAt.Add(3*time.Second))
}
