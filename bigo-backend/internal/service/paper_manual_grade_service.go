package service

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const paperGradingManual = "manual"

type manualPaperStoredResult struct {
	dto.PaperGradeResultVO
	ManualRequestKey  string `json:"manualRequestKey"`
	ManualRequestHash string `json:"manualRequestHash"`
	BaseGradeID       int64  `json:"baseGradeId"`
}

func latestPaperGrade(tx *gorm.DB, userID, paperID int64) (*model.PaperGrade, error) {
	var grade model.PaperGrade
	err := tx.Where("user_id = ? AND paper_id = ?", userID, paperID).Order("id DESC").First(&grade).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &grade, err
}

func manualPaperGradeForm(paper model.PaperExam, latest *model.PaperGrade) (*dto.ManualPaperGradeFormVO, error) {
	questions, scores, total, configured, err := decodePaperExam(paper)
	if err != nil {
		return nil, err
	}
	if len(questions) == 0 || len(questions) > 1000 {
		return nil, errors.New("试卷题目数量无效，无法手动判题")
	}
	if !configured || total <= 0 {
		scores, total, configured = buildPercentagePaperScores(questions), 100, false
	}
	form := &dto.ManualPaperGradeFormVO{PaperID: paper.ID, TotalScore: total, HasConfiguredScores: configured,
		Questions: make([]dto.ManualPaperQuestionVO, 0, len(questions))}
	previous := map[int64]dto.PaperGradeQuestionVO{}
	if latest != nil {
		form.BaseGradeID = latest.ID
		var result dto.PaperGradeResultVO
		if err := json.Unmarshal([]byte(latest.ResultJSON), &result); err != nil {
			return nil, errors.New("已有阅卷记录损坏，无法安全同步复习计划")
		}
		recalculateStoredObjectivePaperResult(&result)
		for _, item := range result.Items {
			if paperGradeUpdatesWrongBookReview(item) {
				previous[item.QuestionID] = item
			}
		}
	}
	seen := make(map[int64]bool, len(questions))
	for index, question := range questions {
		if question.ID <= 0 || seen[question.ID] || math.IsNaN(scores[question.ID]) || math.IsInf(scores[question.ID], 0) || scores[question.ID] < 0 {
			return nil, errors.New("试卷题目或分值快照无效")
		}
		seen[question.ID] = true
		entry := dto.ManualPaperQuestionVO{BankQuestionVO: question, Index: index + 1, MaxScore: scores[question.ID]}
		if old, ok := previous[question.ID]; ok {
			correct := old.Correct
			entry.Correct = &correct
		}
		form.Questions = append(form.Questions, entry)
	}
	return form, nil
}

func (s *PaperManagementService) ManualGradeForm(userID, paperID int64) (*dto.ManualPaperGradeFormVO, error) {
	paper, err := ownedPaperExam(userID, paperID)
	if err != nil {
		return nil, err
	}
	latest, err := latestPaperGrade(repository.DB, userID, paperID)
	if err != nil {
		return nil, err
	}
	return manualPaperGradeForm(*paper, latest)
}

func buildManualPaperGrade(paper model.PaperExam, req dto.ManualPaperGradeRequest) (*dto.PaperGradeResultVO, string, error) {
	if strings.TrimSpace(req.RequestKey) == "" || len(req.RequestKey) > 64 || req.BaseGradeID < 0 {
		return nil, "", errors.New("手动判题提交标识无效")
	}
	form, err := manualPaperGradeForm(paper, nil)
	if err != nil {
		return nil, "", err
	}
	if len(req.Items) != len(form.Questions) {
		return nil, "", errors.New("请逐题标记对错后再保存，未标记的题不会自动按答错处理")
	}
	verdicts := make(map[int64]bool, len(req.Items))
	for _, item := range req.Items {
		if item.QuestionID <= 0 || item.Correct == nil {
			return nil, "", errors.New("每道题都必须明确标记做对或做错")
		}
		if _, exists := verdicts[item.QuestionID]; exists {
			return nil, "", errors.New("手动判题包含重复题目")
		}
		verdicts[item.QuestionID] = *item.Correct
	}
	result := &dto.PaperGradeResultVO{PaperID: paper.ID, PaperCode: paper.PaperCode, GradingMethod: paperGradingManual,
		ScoringMode: "percentage", HasConfiguredScores: form.HasConfiguredScores, TotalScore: form.TotalScore,
		Items: make([]dto.PaperGradeQuestionVO, 0, len(form.Questions))}
	if form.HasConfiguredScores {
		result.ScoringMode = "configured"
	}
	correctCount := 0
	for _, question := range form.Questions {
		correct, exists := verdicts[question.ID]
		if !exists {
			return nil, "", errors.New("手动判题包含不属于该试卷的题目")
		}
		verdict, score := "做错", 0.0
		if correct {
			verdict, score = "做对", question.MaxScore
			correctCount++
		}
		result.Items = append(result.Items, dto.PaperGradeQuestionVO{QuestionID: question.ID, Index: question.Index,
			Type: normalizeQuestionType(question.Type), Title: question.Title, CorrectAnswer: question.Answer,
			RecognizedAnswer: "用户手动标记：" + verdict, AwardedScore: score, MaxScore: question.MaxScore,
			Correct: correct, Confidence: 100, Feedback: "用户手动判题：" + verdict + "。未调用 AI；做对记该题满分，做错记 0 分。",
			AppliedRules: []dto.AppliedGradingRuleVO{}})
		result.EarnedScore += score
	}
	result.EarnedScore = roundPaperScore(result.EarnedScore)
	if result.TotalScore > 0 {
		result.Percentage = roundPaperScore(result.EarnedScore / result.TotalScore * 100)
	}
	result.Summary = fmt.Sprintf("手动判题：%d 题做对，%d 题做错。做对记满分，做错记 0 分；未调用 AI。", correctCount, len(form.Questions)-correctCount)
	canonical, _ := json.Marshal(struct {
		BaseGradeID int64
		Items       []dto.PaperGradeQuestionVO
	}{req.BaseGradeID, result.Items})
	return result, fmt.Sprintf("%x", sha256.Sum256(canonical)), nil
}

// Saving a verdict and advancing the review cycle is one atomic, idempotent
// event. The paper lock also serialises submissions with the AI task queue.
func (s *PaperManagementService) ManualGrade(userID, paperID int64, req dto.ManualPaperGradeRequest) (*dto.PaperGradeResultVO, error) {
	var saved *dto.PaperGradeResultVO
	err := repository.DB.Transaction(func(tx *gorm.DB) error {
		var paper model.PaperExam
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", paperID, userID).First(&paper).Error; err != nil {
			return errors.New("试卷不存在或无权限")
		}
		result, fingerprint, err := buildManualPaperGrade(paper, req)
		if err != nil {
			return err
		}
		var duplicate model.PaperGrade
		err = tx.Where("paper_id = ? AND user_id = ? AND JSON_UNQUOTE(JSON_EXTRACT(result_json, '$.manualRequestKey')) = ?",
			paperID, userID, req.RequestKey).First(&duplicate).Error
		if err == nil {
			var stored manualPaperStoredResult
			if json.Unmarshal([]byte(duplicate.ResultJSON), &stored) != nil || stored.ManualRequestHash != fingerprint {
				return errors.New("提交标识已用于其他判题结果，请重新打开手动判题")
			}
			saved = &stored.PaperGradeResultVO
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var active int64
		if err := tx.Model(&model.PaperGradeTask{}).Where("paper_id = ? AND user_id = ? AND status IN ?", paperID, userID,
			[]string{gradeTaskQueued, gradeTaskRunning}).Count(&active).Error; err != nil {
			return err
		}
		if active > 0 {
			return errors.New("该试卷正在 AI 阅卷，请等待完成后再手动判题")
		}
		latest, err := latestPaperGrade(tx, userID, paperID)
		if err != nil {
			return err
		}
		latestID := int64(0)
		if latest != nil {
			latestID = latest.ID
		}
		if latestID != req.BaseGradeID {
			return errors.New("试卷已有新的阅卷记录，请重新打开手动判题后再保存")
		}
		if latest != nil {
			var previous dto.PaperGradeResultVO
			if json.Unmarshal([]byte(latest.ResultJSON), &previous) != nil {
				return errors.New("已有阅卷记录损坏，无法安全同步复习计划")
			}
		}
		if paper.SourceType == paperSourceWrongBook {
			var book model.WrongBook
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", paper.SourceID, userID).First(&book).Error; err != nil {
				return errors.New("原错题本不存在或无权限，无法同步复习计划")
			}
			reviewItems := result.Items
			if latest != nil {
				reviewItems = changedReliablePaperGradeItems(latest.ResultJSON, reviewItems)
			}
			if len(reviewItems) > 0 {
				var lockedItems []model.WrongBookItem
				if err := wrongBookItemsForOwnedBook(tx, book).Clauses(clause.Locking{Strength: "UPDATE"}).Find(&lockedItems).Error; err != nil {
					return err
				}
				for _, index := range applyPaperGradesToWrongBookItems(lockedItems, book, reviewItems, time.Now()) {
					if err := tx.Save(&lockedItems[index]).Error; err != nil {
						return err
					}
				}
			}
			result.Summary += " 已同步错题复习计划；与上一条可靠结果相同的题目不会重复推进轮次。"
		} else if paper.SourceType != paperSourceBank {
			return errors.New("不支持的试卷来源")
		}
		grade := model.PaperGrade{PaperID: paper.ID, UserID: userID, BankID: paper.BankID, EarnedScore: result.EarnedScore,
			TotalScore: result.TotalScore, Percentage: result.Percentage, Summary: result.Summary, ResultJSON: "{}"}
		if err := tx.Create(&grade).Error; err != nil {
			return err
		}
		result.GradeID, result.GradedAt = grade.ID, grade.CreatedAt.Format("2006-01-02 15:04:05")
		encoded, err := json.Marshal(manualPaperStoredResult{*result, req.RequestKey, fingerprint, req.BaseGradeID})
		if err != nil {
			return err
		}
		if err := tx.Model(&grade).UpdateColumn("result_json", string(encoded)).Error; err != nil {
			return err
		}
		saved = result
		return nil
	})
	return saved, err
}
