package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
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
	typeName := normalizeQuestionType(item.QuestionType)
	open := typeName == "open"
	blank := typeName == "blank"
	method := strings.ToLower(strings.TrimSpace(req.GradingMethod))
	if method != "" && method != "ai" && method != "manual" {
		return result, errors.New("不支持的判分方式")
	}
	if method != "" && !open && !blank {
		return result, errors.New("仅填空题和问答题支持选择 AI 或手动判定")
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
	if blank && method == "" {
		reference := normalizeBlankAnswerFormatting(item.CorrectAnswer)
		if reference != "" && reference == normalizeBlankAnswerFormatting(result.UserAnswer) {
			result.Correct = true
			return result, nil
		}
		if blankPracticeHasMath(item.QuestionTitle+"\n"+item.CorrectAnswer) || strings.Contains(result.UserAnswer, "![") {
			return result, errors.New("该填空需要核对公式或图片，请选择 AI 判分，或对照答案后手动标记")
		}
	}
	if !open && !(blank && method == "ai") {
		result.Correct = compareAnswer(item.CorrectAnswer, result.UserAnswer, item.QuestionType)
		return result, nil
	}
	if grade == nil {
		return result, errors.New("AI 判分服务不可用，可选择手动标记")
	}
	questionMarkdown := composeOpenQuestionMarkdown(item.QuestionTitle, parseOpenSubQuestionsFromDB(item.SubQuestionsJSON))
	if blank {
		questionMarkdown = "【填空题核对】按题干顺序逐空核对。接受数学等价表达，不因 LaTeX 写法、分式排版或变量乘法记号不同扣分；未填写的空不得视为正确。图片无法辨认时明确说明，不猜测作答。\n\n" + item.QuestionTitle
	}
	score, correct, feedback, err := grade(ctx, questionMarkdown, result.CorrectAnswer, result.Analysis, result.UserAnswer)
	if err != nil {
		return result, fmt.Errorf("AI 判分失败: %w", err)
	}
	result.GradingMethod, result.Correct, result.AIScore, result.AIFeedback = "ai", correct, &score, feedback
	return result, nil
}

var blankMathPattern = regexp.MustCompile(`\$|\\(?:frac|dfrac|tfrac|sqrt|ln|int|sum|sin|cos|begin|\(|\[)|[²³√]`)
var blankMathFormatCommand = regexp.MustCompile(`\\(?:left|right|displaystyle|textstyle)\b\s*`)

func blankPracticeHasMath(value string) bool {
	return blankMathPattern.MatchString(value)
}

// Only presentation differences are normalized. This is not an algebra solver:
// anything not verified by this comparison remains available to AI or explicit
// self-assessment instead of being silently recorded as a wrong formula.
func normalizeBlankAnswerFormatting(value string) string {
	value = strings.TrimSpace(value)
	for _, pair := range [][2]string{{"$$", ""}, {"$", ""}, {`\(`, ""}, {`\)`, ""}, {`\[`, ""}, {`\]`, ""}, {`\dfrac`, `\frac`}, {`\tfrac`, `\frac`}} {
		value = strings.ReplaceAll(value, pair[0], pair[1])
	}
	value = blankMathFormatCommand.ReplaceAllString(value, "")
	return strings.TrimSpace(value)
}
