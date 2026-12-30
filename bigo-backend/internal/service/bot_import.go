package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Keep the provider's response out of personal messages and logs. Web
// callers retain the previous error contract; bot callers get a safe category.
type wrongImportError struct {
	stage string
	cause error
}

func (e *wrongImportError) Error() string { return e.cause.Error() }
func (e *wrongImportError) Unwrap() error { return e.cause }

var botHTTPCode = regexp.MustCompile(`(?i)(?:status code: |http )([1-5][0-9]{2})\b`)

func botOCRReason(err error) string {
	msg := strings.ToLower(err.Error())
	code := ""
	if match := botHTTPCode.FindStringSubmatch(msg); len(match) == 2 {
		code = match[1]
	}
	switch {
	case code == "402" || strings.Contains(msg, "余额不足") || strings.Contains(msg, "insufficient_quota") || strings.Contains(msg, "insufficient balance"):
		return "AI 识图余额不足，请充值或切换识图配置。"
	case code == "401" || code == "403":
		return "AI 识图授权失败，请检查识图配置。"
	case code == "429":
		return "AI 识图请求过于频繁，请稍后再试。"
	case errors.Is(err, context.DeadlineExceeded) || strings.Contains(msg, "timeout"):
		return "AI 识图超时。"
	case strings.Contains(msg, "没有识别到"):
		return "未识别到完整题目。"
	case strings.Contains(msg, "格式错误") || strings.Contains(msg, "未返回"):
		return "AI 识图结果不完整。"
	case code != "":
		return "AI 识图服务返回 HTTP " + code + "。"
	default:
		return "AI 识图暂时不可用。"
	}
}

const pendingChapter = "待识别"
const pendingReply = "已存原图，待识别"

var pendingPhotoTitle = regexp.MustCompile(`^待识别题图 · [a-f0-9]{24}$`)

func pendingPhotoDraft(data []byte) dto.AIQuestionDraftVO {
	// A distinct key for each photo prevents a generic title from merging
	// unrelated pictures. The internal title is not rendered on the exam.
	sum := sha256.Sum256(data)
	return dto.AIQuestionDraftVO{Title: fmt.Sprintf("待识别题图 · %x", sum[:12]), Type: "open", Chapter: pendingChapter}
}

func isPendingPhoto(item model.WrongBookItem) bool {
	return item.SourceType == wrongBookSourceAI && item.BankID == nil && item.QuestionID == nil &&
		item.QuestionChapter == pendingChapter && pendingPhotoTitle.MatchString(item.QuestionTitle) &&
		item.Answer == "" && item.Analysis == "" && item.QuestionType == "open" && len(parseStringSlice(item.OptionsJSON)) == 0 &&
		item.UseOriginalImage != nil && *item.UseOriginalImage && len(parseStringSlice(item.ImageURLsJSON)) == 1
}

// Reporting a failed import to the user is not a successful import.
type botOutcome struct {
	state, reason string
	delivery      error
}

func (e *botOutcome) Error() string { return e.reason }
func (e *botOutcome) Unwrap() error { return e.delivery }

func botFailure(reply func(string) error, reason string) error {
	return &botOutcome{"failed", reason, reply(reason)}
}

func botState(eventID int64, err error) (string, string) {
	if err == nil {
		return "done", ""
	}
	var issue *botOutcome
	state, reason := "failed", "回执发送未确认，请先核对错题本"
	if errors.As(err, &issue) {
		state, reason = issue.state, issue.reason
		if issue.delivery != nil {
			reason += "；消息回执未确认"
		}
	}
	// Do not log user text or provider errors. 'reason' is kept for the owner.
	log.Printf("study bot event=%d state=%s receipt_failed=%t", eventID, state, issue == nil || issue.delivery != nil)
	return state, truncateWrongBookRunes(reason, 170)
}

func botImportFailure(err error, bookName string, reply func(string) error) error {
	var issue *wrongImportError
	if errors.As(err, &issue) {
		switch issue.stage {
		case "ocr":
			return botFailure(reply, "未录入。"+botOCRReason(issue.cause))
		case "storage":
			return botFailure(reply, "未录入。题图存储失败，请保留原图并检查 Bigo 图片存储配置。")
		}
	}
	return botFailure(reply, "写入未确认，请先在「"+bookName+"」核对，避免重复提交。")
}

func botRetryOCR(ctx context.Context, uid int64, arg string, reply func(string) error) error {
	id, err := strconv.ParseInt(strings.TrimPrefix(strings.TrimSpace(arg), "#"), 10, 64)
	if err != nil || id <= 0 {
		return reply("请发送「补识别 #编号」，编号见原图保存回执。")
	}
	var item model.WrongBookItem
	err = repository.DB.WithContext(ctx).Joins("JOIN wrong_book w ON w.id=wrong_book_item.wrong_book_id AND w.deleted_at IS NULL").
		Where("wrong_book_item.id = ? AND w.user_id = ? AND wrong_book_item.user_id = ?", id, uid, uid).First(&item).Error
	if err != nil || !isPendingPhoto(item) {
		return botFailure(reply, "未找到这条待识别原图，可能已识别、编辑或移除。")
	}
	raw := parseStringSlice(item.ImageURLsJSON)[0]
	data, _, err := readOwnedStudyImage(ctx, uid, raw)
	if err != nil {
		return botFailure(reply, "原图读取失败，未修改错题。")
	}
	part, err := botImagePart(data, 0)
	if err != nil || pendingPhotoDraft(data).Title != item.QuestionTitle {
		return botFailure(reply, "原图内容不一致，未修改错题。")
	}
	questions, err := DefaultAiService.ParseWrongBookQuestions(ctx, "请重新识别这张题图。", []aiImportFilePart{part}, nil)
	if err != nil {
		return botFailure(reply, botOCRReason(err)+"原图仍保留，无需重发。")
	}
	if len(questions) != 1 {
		return botFailure(reply, "识别到多道题，已保留整张原图。请在错题本核对或分题录入。")
	}
	question := questions[0]
	if !aiQuestionOCRTextLooksComplete(question.Title, question.Type, question.Options) {
		return botFailure(reply, "题干或选项识别不完整，已保留原图。")
	}
	err = repository.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var book model.WrongBook
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", item.WrongBookID, uid).First(&book).Error; err != nil {
			return err
		}
		var current model.WrongBookItem
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND wrong_book_id = ? AND user_id = ?", item.ID, book.ID, uid).First(&current).Error; err != nil {
			return err
		}
		if !isPendingPhoto(current) || current.QuestionTitle != item.QuestionTitle || current.ImageURLsJSON != item.ImageURLsJSON {
			return errors.New("stale photo")
		}
		var others []model.WrongBookItem
		if err := tx.Select("question_title,question_type,options_json").Where("wrong_book_id = ? AND id <> ?", book.ID, item.ID).Find(&others).Error; err != nil {
			return err
		}
		for _, other := range others {
			if wrongBookItemContentKey(other) == wrongBookAIQuestionKey(question) {
				return errBotDuplicate
			}
		}
		// Never replace the review history, ID or original image, even when the
		// user has reviewed the photograph while waiting for OCR.
		return tx.Model(&current).Updates(map[string]any{
			"question_title": question.Title, "question_type": normalizeQuestionType(question.Type),
			"question_chapter": truncateWrongBookRunes(question.Chapter, 128),
			"options_json":     marshalStringSlice(cleanOptionList(question.Options)), "answer": question.Answer, "analysis": question.Analysis,
			"image_choice_manual": false, "use_original_image": aiQuestionUsesOriginalImage(question, 1),
		}).Error
	})
	if errors.Is(err, errBotDuplicate) {
		return botFailure(reply, "本内已有相同题目，未覆盖已有答案，已保留原图供核对。")
	}
	if err != nil {
		return botFailure(reply, "补识别写入未确认，请先在错题本核对。")
	}
	return reply(fmt.Sprintf("已补识别 #%d，复习进度不变。\n%s", id, truncateWrongBookRunes(question.Title, 84)))
}

var errBotDuplicate = errors.New("duplicate recognized question")
