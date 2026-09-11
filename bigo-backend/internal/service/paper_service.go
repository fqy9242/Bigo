package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const (
	maxPaperQuestionScore = 1000
	maxPaperTotalScore    = 10000
)

type paperBuildOptions struct {
	IncludeAnswerSheet   bool
	IncludeInlineAnswers bool
	PaperCode            string
	QuestionScores       map[int64]float64
	TotalScore           float64
	HasConfiguredScores  bool
}

func resolvePaperQuestionScores(
	questions []dto.BankQuestionVO,
	typeScores map[string]float64,
	questionScores []dto.PaperQuestionScoreRequest,
) (map[int64]float64, float64, bool, error) {
	normalizedTypeScores := make(map[string]float64, len(typeScores))
	for rawType, score := range typeScores {
		questionType := strings.ToLower(strings.TrimSpace(rawType))
		if !isKnownPaperQuestionType(questionType) {
			return nil, 0, false, fmt.Errorf("不支持的题型分值: %s", rawType)
		}
		normalized, err := normalizePaperScore(score)
		if err != nil {
			return nil, 0, false, fmt.Errorf("%s分值无效: %w", questionTypeLabel(questionType), err)
		}
		if normalized > 0 {
			normalizedTypeScores[questionType] = normalized
		}
	}

	questionByID := make(map[int64]dto.BankQuestionVO, len(questions))
	for _, question := range questions {
		questionByID[question.ID] = question
	}
	overrides := make(map[int64]float64, len(questionScores))
	for _, item := range questionScores {
		if _, ok := questionByID[item.QuestionID]; !ok {
			return nil, 0, false, fmt.Errorf("单题分值对应的题目 %d 不在本次试卷中", item.QuestionID)
		}
		normalized, err := normalizePaperScore(item.Score)
		if err != nil {
			return nil, 0, false, fmt.Errorf("题目 %d 的分值无效: %w", item.QuestionID, err)
		}
		if normalized > 0 {
			overrides[item.QuestionID] = normalized
		}
	}

	result := make(map[int64]float64, len(questions))
	total := 0.0
	for _, question := range questions {
		score := normalizedTypeScores[normalizeQuestionType(question.Type)]
		if override, ok := overrides[question.ID]; ok {
			score = override
		}
		if score <= 0 {
			continue
		}
		result[question.ID] = score
		total += score
		if total > maxPaperTotalScore {
			return nil, 0, false, fmt.Errorf("试卷总分不能超过 %d 分", maxPaperTotalScore)
		}
	}
	total = roundPaperScore(total)
	return result, total, len(result) > 0, nil
}

func normalizePaperScore(score float64) (float64, error) {
	if math.IsNaN(score) || math.IsInf(score, 0) || score < 0 {
		return 0, errors.New("分值不能为负数或非数字")
	}
	if score > maxPaperQuestionScore {
		return 0, fmt.Errorf("单题分值不能超过 %d 分", maxPaperQuestionScore)
	}
	return roundPaperScore(score), nil
}

func roundPaperScore(score float64) float64 {
	return math.Round(score*100) / 100
}

func isKnownPaperQuestionType(questionType string) bool {
	switch questionType {
	case "single", "multi", "judge", "blank", "open":
		return true
	default:
		return false
	}
}

func generatePaperCode() (string, error) {
	buffer := make([]byte, 8)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return "BG" + strings.ToUpper(hex.EncodeToString(buffer)), nil
}

func persistPaperExam(
	userID int64,
	bankID int64,
	title string,
	paperCode string,
	questionIDs []int64,
	scores map[int64]float64,
	totalScore float64,
	hasConfiguredScores bool,
) error {
	questionIDsJSON, err := json.Marshal(questionIDs)
	if err != nil {
		return err
	}
	scoresJSON, err := json.Marshal(scores)
	if err != nil {
		return err
	}

	paper := model.PaperExam{
		PaperCode:           paperCode,
		UserID:              userID,
		BankID:              bankID,
		Title:               title,
		QuestionIDsJSON:     string(questionIDsJSON),
		QuestionScoresJSON:  string(scoresJSON),
		TotalScore:          totalScore,
		HasConfiguredScores: hasConfiguredScores,
	}
	return repository.DB.Create(&paper).Error
}
