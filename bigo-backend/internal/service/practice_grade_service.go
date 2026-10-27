package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
)

type practiceOpenGrader func(context.Context, string, string, string, string) (int, bool, string, error)

type practiceAnswerEvaluation struct {
	UserAnswer, CorrectAnswer, Analysis, AIFeedback, GradingMethod string
	Correct                                                        bool
	AIScore                                                        *int
}

// Manual self-assessment is explicit and only available for subjective practice.
// Do not trust the legacy client `correct` flag for automatically graded questions.
func resolvePracticeAnswer(ctx context.Context, item model.QuestionItem, req dto.SubmitQuestionRequest, grade practiceOpenGrader) (practiceAnswerEvaluation, error) {
	result := practiceAnswerEvaluation{CorrectAnswer: item.CorrectAnswer, Analysis: item.QuestionAnalysis, GradingMethod: "automatic"}
	open := normalizeQuestionType(item.QuestionType) == "open"
	method := strings.ToLower(strings.TrimSpace(req.GradingMethod))
	if method != "" && method != "ai" && method != "manual" {
		return result, errors.New("不支持的判分方式")
	}
	if method != "" && !open {
		return result, errors.New("仅问答题支持选择 AI 或手动判定")
	}
	if method == "manual" && req.ManualCorrect == nil {
		return result, errors.New("请选择手动标记答对或答错")
	}
	if method != "manual" && req.ManualCorrect != nil {
		return result, errors.New("请明确选择手动判定方式")
	}
	result.UserAnswer = firstNonEmpty(strings.TrimSpace(req.UserAnswer), strings.TrimSpace(req.SelectedOption))
	if open {
		subQuestions := parseOpenSubQuestionsFromDB(item.SubQuestionsJSON)
		result.CorrectAnswer = composeOpenReferenceAnswer(item.CorrectAnswer, subQuestions)
		result.Analysis = composeOpenAnalysis(item.QuestionAnalysis, subQuestions)
	}
	if method == "manual" {
		result.GradingMethod = "manual"
		result.Correct = *req.ManualCorrect
		if result.UserAnswer == "" {
			label := "答错"
			if result.Correct {
				label = "答对"
			}
			result.UserAnswer = "线下作答（手动标记" + label + "）"
		}
		return result, nil // No AI score or AI feedback is manufactured.
	}
	if result.UserAnswer == "" {
		return result, errors.New("请先填写答案")
	}
	if !open {
		result.Correct = compareAnswer(item.CorrectAnswer, result.UserAnswer, item.QuestionType)
		return result, nil
	}
	if grade == nil {
		return result, errors.New("AI 判分服务不可用，可选择手动标记")
	}
	score, correct, feedback, err := grade(ctx, composeOpenQuestionMarkdown(item.QuestionTitle, parseOpenSubQuestionsFromDB(item.SubQuestionsJSON)), result.CorrectAnswer, result.Analysis, result.UserAnswer)
	if err != nil {
		return result, fmt.Errorf("AI 判分失败: %w", err)
	}
	result.GradingMethod, result.Correct, result.AIScore, result.AIFeedback = "ai", correct, &score, feedback
	return result, nil
}
