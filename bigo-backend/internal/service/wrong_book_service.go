package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/mail"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const wrongBookAIHistoryLimit = 12

const (
	wrongBookSourceAutomatic = "automatic"
	wrongBookSourceManual    = "manual"
	wrongBookSourceAI        = "ai"
)

var defaultWrongBookReminderDays = []int{1, 7, 14, 30}

var wrongBookQuestionTypeAliases = map[string][]string{
	"single": {"single", "single_choice", "single-choice", "radio", "choice", "单选", "单选题"},
	"multi":  {"multi", "multiple", "multiple_choice", "multiple-choice", "checkbox", "多选", "多选题"},
	"judge":  {"judge", "boolean", "true_false", "judgement", "判断", "判断题"},
	"blank":  {"blank", "fill", "fill_blank", "fill-in-the-blank", "填空", "填空题"},
	"open":   {"open", "qa", "essay", "short_answer", "short-answer", "问答", "问答题", "开放题", "简答", "简答题"},
}

type WrongBookService struct{}

var DefaultWrongBookService = &WrongBookService{}

// wrongBookItemsForOwnedBook must only be used after the caller has verified
// ownership of book. The book is the ownership boundary; WrongBookItem.UserID
// is denormalized legacy data and must not make valid rows disappear.
func wrongBookItemsForOwnedBook(db *gorm.DB, book model.WrongBook) *gorm.DB {
	return db.Where("wrong_book_id = ?", book.ID)
}

func (s *WrongBookService) List(userID int64) ([]dto.WrongBookVO, error) {
	defaultBook, err := s.ensureDefaultBook(userID)
	if err != nil {
		return nil, err
	}
	if _, err := s.ensureDefaultImportBook(userID); err != nil {
		return nil, err
	}
	if err := s.syncLegacyItems(userID, defaultBook); err != nil {
		return nil, err
	}

	var books []model.WrongBook
	if err := repository.DB.Where("user_id = ?", userID).Order("is_default desc, updated_at desc, id asc").Find(&books).Error; err != nil {
		return nil, err
	}
	result := make([]dto.WrongBookVO, 0, len(books))
	for _, book := range books {
		vo, err := s.buildBookVO(book)
		if err != nil {
			return nil, err
		}
		result = append(result, *vo)
	}
	return result, nil
}

func (s *WrongBookService) Create(userID int64, req dto.CreateWrongBookRequest) (*dto.WrongBookVO, error) {
	name, err := validateWrongBookName(req.Name)
	if err != nil {
		return nil, err
	}
	if err := ensureWrongBookNameAvailable(userID, 0, name); err != nil {
		return nil, err
	}
	days, err := normalizeReminderDays(req.ReminderDays)
	if err != nil {
		return nil, err
	}
	email, err := validateReminderEmail(req.EmailEnabled, req.ReminderEmail)
	if err != nil {
		return nil, err
	}
	book := model.WrongBook{
		UserID:           userID,
		Name:             name,
		Description:      truncateWrongBookRunes(strings.TrimSpace(req.Description), 255),
		ReminderEnabled:  req.ReminderEnabled,
		ReminderDaysJSON: marshalReminderDays(days),
		EmailEnabled:     req.EmailEnabled,
		ReminderEmail:    email,
	}
	if err := repository.DB.Create(&book).Error; err != nil {
		return nil, err
	}
	return s.buildBookVO(book)
}

func (s *WrongBookService) Update(userID, bookID int64, req dto.UpdateWrongBookRequest) (*dto.WrongBookVO, error) {
	book, err := s.ensureBookOwner(userID, bookID)
	if err != nil {
		return nil, err
	}
	name, err := validateWrongBookName(req.Name)
	if err != nil {
		return nil, err
	}
	if err := ensureWrongBookNameAvailable(userID, bookID, name); err != nil {
		return nil, err
	}
	days, err := normalizeReminderDays(req.ReminderDays)
	if err != nil {
		return nil, err
	}
	email, err := validateReminderEmail(req.EmailEnabled, req.ReminderEmail)
	if err != nil {
		return nil, err
	}

	wasEnabled := book.ReminderEnabled
	book.Name = name
	book.Description = truncateWrongBookRunes(strings.TrimSpace(req.Description), 255)
	book.ReminderEnabled = req.ReminderEnabled
	book.ReminderDaysJSON = marshalReminderDays(days)
	book.EmailEnabled = req.EmailEnabled
	book.ReminderEmail = email
	if err := repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(book).Error; err != nil {
			return err
		}
		if !book.ReminderEnabled {
			return tx.Model(&model.WrongBookItem{}).
				Where("wrong_book_id = ? AND mastered = ?", book.ID, false).
				Updates(map[string]interface{}{"next_review_at": nil, "reminder_sent_at": nil}).Error
		}
		if !wasEnabled {
			next := time.Now().AddDate(0, 0, days[0])
			return tx.Model(&model.WrongBookItem{}).
				Where("wrong_book_id = ? AND mastered = ?", book.ID, false).
				Updates(map[string]interface{}{"review_stage": 0, "next_review_at": next, "reminder_sent_at": nil}).Error
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return s.buildBookVO(*book)
}

func (s *WrongBookService) SetDefaultImport(userID, bookID int64) (*dto.WrongBookVO, error) {
	book, err := s.ensureBookOwner(userID, bookID)
	if err != nil {
		return nil, err
	}
	if err := repository.DB.Transaction(func(tx *gorm.DB) error {
		return setDefaultImportBook(tx, userID, bookID)
	}); err != nil {
		return nil, err
	}
	book.IsImportDefault = true
	return s.buildBookVO(*book)
}

func (s *WrongBookService) Delete(userID, bookID int64) error {
	book, err := s.ensureBookOwner(userID, bookID)
	if err != nil {
		return err
	}
	if book.IsDefault {
		return errors.New("默认错题本不能删除")
	}
	var fallbackBook *model.WrongBook
	if book.IsImportDefault {
		fallbackBook, err = s.ensureDefaultBook(userID)
		if err != nil {
			return err
		}
	}
	var ownedPaperIDs []int64
	if err := repository.DB.Model(&model.PaperExam{}).
		Where("user_id = ? AND source_type = ? AND source_id = ?", userID, paperSourceWrongBook, book.ID).
		Pluck("id", &ownedPaperIDs).Error; err != nil {
		return err
	}
	if err := DefaultPaperGradeHistoryService.DeleteForPapers(userID, ownedPaperIDs); err != nil {
		return err
	}
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		if fallbackBook != nil {
			if err := setDefaultImportBook(tx, userID, fallbackBook.ID); err != nil {
				return err
			}
		}
		var paperIDs []int64
		if err := tx.Unscoped().Model(&model.PaperExam{}).
			Where("user_id = ? AND source_type = ? AND source_id = ?", userID, paperSourceWrongBook, book.ID).
			Pluck("id", &paperIDs).Error; err != nil {
			return err
		}
		if len(paperIDs) > 0 {
			if err := tx.Unscoped().Where("paper_id IN ?", paperIDs).Delete(&model.PaperGrade{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Unscoped().
			Where("user_id = ? AND source_type = ? AND source_id = ?", userID, paperSourceWrongBook, book.ID).
			Delete(&model.PaperExam{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("wrong_book_id = ?", book.ID).Delete(&model.WrongBookAIMessage{}).Error; err != nil {
			return err
		}
		if err := tx.Where("wrong_book_id = ?", book.ID).Delete(&model.WrongBookItem{}).Error; err != nil {
			return err
		}
		return tx.Delete(book).Error
	})
}

func (s *WrongBookService) AddQuestion(userID, bookID int64, req dto.AddWrongBookQuestionRequest) (*dto.WrongBookItemVO, error) {
	book, err := s.ensureBookOwner(userID, bookID)
	if err != nil {
		return nil, err
	}
	if _, err := DefaultBankService.ensureBankReadable(userID, req.BankID); err != nil {
		return nil, err
	}
	question, err := DefaultBankService.getBankQuestion(req.BankID, req.QuestionID)
	if err != nil {
		return nil, err
	}
	item, err := s.upsertLinkedQuestion(repository.DB, userID, *book, question, wrongBookSourceManual, true)
	if err != nil {
		return nil, err
	}
	return s.buildItemVO(*item, time.Now())
}

func (s *WrongBookService) ListItems(
	userID, bookID int64,
	reviewScope, questionType string,
	includeMastered bool,
) ([]dto.WrongBookItemVO, error) {
	book, err := s.ensureBookOwner(userID, bookID)
	if err != nil {
		return nil, err
	}
	if book.IsDefault {
		if err := s.syncLegacyItems(userID, book); err != nil {
			return nil, err
		}
	}

	now := time.Now()
	query := wrongBookItemsForOwnedBook(repository.DB, *book)
	query, err = filterWrongBookItemsByQuestionType(query, questionType)
	if err != nil {
		return nil, err
	}
	reviewStart, reviewEnd, err := wrongBookReviewDateRange(reviewScope, now)
	if err != nil {
		return nil, err
	}
	if reviewEnd != nil {
		query = query.Where("mastered = ? AND next_review_at IS NOT NULL", false)
		if reviewStart != nil {
			query = query.Where("next_review_at >= ?", *reviewStart)
		}
		query = query.Where("next_review_at < ?", *reviewEnd)
	} else if !includeMastered {
		query = query.Where("mastered = ?", false)
	}
	var items []model.WrongBookItem
	if err := orderWrongBookItemsNewestFirst(query).Find(&items).Error; err != nil {
		return nil, err
	}
	result := make([]dto.WrongBookItemVO, 0, len(items))
	for _, item := range items {
		vo, err := s.buildItemVO(item, now)
		if err != nil {
			return nil, err
		}
		result = append(result, *vo)
	}
	return result, nil
}

func NormalizeWrongBookQuestionTypeFilter(value string) (string, error) {
	questionType := strings.ToLower(strings.TrimSpace(value))
	if questionType == "" || questionType == "all" {
		return "all", nil
	}
	for canonical, aliases := range wrongBookQuestionTypeAliases {
		for _, alias := range aliases {
			if questionType == alias {
				return canonical, nil
			}
		}
	}
	return "", errors.New("题型筛选参数错误")
}

func filterWrongBookItemsByQuestionType(query *gorm.DB, value string) (*gorm.DB, error) {
	questionType, err := NormalizeWrongBookQuestionTypeFilter(value)
	if err != nil {
		return nil, err
	}
	if questionType == "all" {
		return query, nil
	}

	column := "LOWER(TRIM(COALESCE(question_type, '')))"
	if questionType != "single" {
		return query.Where(column+" IN ?", wrongBookQuestionTypeAliases[questionType]), nil
	}

	// The rest of the system treats empty, unknown and legacy values as single
	// choice. Keep the filter consistent with normalizeQuestionType instead of
	// silently hiding those historical questions.
	nonSingleAliases := make([]string, 0)
	for _, candidate := range []string{"multi", "judge", "blank", "open"} {
		nonSingleAliases = append(nonSingleAliases, wrongBookQuestionTypeAliases[candidate]...)
	}
	return query.Where(column+" NOT IN ?", nonSingleAliases), nil
}

func wrongBookReviewDateRange(scope string, now time.Time) (*time.Time, *time.Time, error) {
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	switch strings.ToLower(strings.TrimSpace(scope)) {
	case "", "all":
		return nil, nil, nil
	case "today":
		return nil, &tomorrow, nil
	case "tomorrow":
		dayAfterTomorrow := tomorrow.AddDate(0, 0, 1)
		return &tomorrow, &dayAfterTomorrow, nil
	default:
		return nil, nil, errors.New("复习日期筛选参数错误")
	}
}

func orderWrongBookItemsNewestFirst(query *gorm.DB) *gorm.DB {
	return query.Order("wrong_book_item.created_at DESC, wrong_book_item.id DESC")
}

func (s *WrongBookService) ExportPDF(
	userID, bookID int64,
	req dto.ExportCustomWrongBookPDFRequest,
) ([]byte, string, int, string, int64, error) {
	book, err := s.ensureBookOwner(userID, bookID)
	if err != nil {
		return nil, "", 0, "", 0, err
	}
	if book.IsDefault {
		if err := s.syncLegacyItems(userID, book); err != nil {
			return nil, "", 0, "", 0, err
		}
	}
	now := time.Now()
	query := wrongBookItemsForOwnedBook(repository.DB, *book).Where("mastered = ?", false)
	if req.DueOnly {
		query = query.Where("next_review_at IS NOT NULL AND next_review_at < ?", reminderDueDayEnd(now))
	}
	var items []model.WrongBookItem
	if err := query.Order("next_review_at asc, updated_at desc").Find(&items).Error; err != nil {
		return nil, "", 0, "", 0, err
	}
	if len(items) == 0 {
		if req.DueOnly {
			return nil, "", 0, "", 0, errors.New("今天没有到期错题")
		}
		return nil, "", 0, "", 0, errors.New("当前错题本没有可导出的题目")
	}
	questionCount := len(wrongBookPaperQuestions(items))
	data, paperCode, paperID, err := s.createReviewPaper(userID, *book, items, req.IncludeAnswerSheet)
	if err != nil {
		return nil, "", 0, "", 0, err
	}
	filename := paperExportFilename(book.Name+"-review", paperCode, time.Now())
	return data, filename, questionCount, paperCode, paperID, nil
}

func (s *WrongBookService) ListPapers(userID, bookID int64) ([]dto.PaperExamVO, error) {
	if _, err := s.ensureBookOwner(userID, bookID); err != nil {
		return nil, err
	}
	var papers []model.PaperExam
	if err := repository.DB.
		Where("user_id = ? AND source_type = ? AND source_id = ?", userID, paperSourceWrongBook, bookID).
		Order("created_at desc").
		Limit(50).
		Find(&papers).Error; err != nil {
		return nil, err
	}
	return buildPaperExamVOs(userID, papers)
}

func (s *WrongBookService) DeletePaper(userID, bookID, paperID int64) error {
	if _, err := s.ensureBookOwner(userID, bookID); err != nil {
		return err
	}
	var paper model.PaperExam
	if err := repository.DB.
		Where(
			"id = ? AND user_id = ? AND source_type = ? AND source_id = ?",
			paperID,
			userID,
			paperSourceWrongBook,
			bookID,
		).
		First(&paper).Error; err != nil {
		return errors.New("试卷不存在或无权限")
	}
	if err := DefaultPaperGradeHistoryService.DeleteForPapers(userID, []int64{paper.ID}); err != nil {
		return err
	}
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("paper_id = ? AND user_id = ?", paper.ID, userID).
			Delete(&model.PaperGrade{}).Error; err != nil {
			return err
		}
		return tx.Delete(&paper).Error
	})
}

func (s *WrongBookService) GradePaperImages(
	ctx context.Context,
	userID, bookID, paperID int64,
	confirmExternalAI bool,
	imageHeaders []*multipart.FileHeader,
) (*dto.PaperGradeResultVO, error) {
	if !confirmExternalAI {
		return nil, errors.New("请先确认允许将答卷图片发送到当前配置的外部 AI 服务")
	}
	if _, err := s.ensureBookOwner(userID, bookID); err != nil {
		return nil, err
	}
	var paper model.PaperExam
	if err := repository.DB.
		Where(
			"id = ? AND user_id = ? AND source_type = ? AND source_id = ?",
			paperID,
			userID,
			paperSourceWrongBook,
			bookID,
		).
		First(&paper).Error; err != nil {
		return nil, errors.New("试卷不存在或无权限")
	}
	task, err := DefaultPaperGradeTaskService.Submit(userID, paper.ID, confirmExternalAI, imageHeaders, "")
	if err != nil {
		return nil, err
	}
	return DefaultPaperGradeTaskService.Wait(ctx, userID, task.ID)
}

func (s *WrongBookService) applyPaperGradeToReviewSchedule(
	book model.WrongBook,
	gradeItems []dto.PaperGradeQuestionVO,
) error {
	now := time.Now()
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		return applyPaperGradeToReviewScheduleTx(tx, book, gradeItems, now)
	})
}

func applyPaperGradeToReviewScheduleTx(tx *gorm.DB, book model.WrongBook, gradeItems []dto.PaperGradeQuestionVO, now time.Time) error {
	var items []model.WrongBookItem
	if err := wrongBookItemsForOwnedBook(tx, book).Find(&items).Error; err != nil {
		return err
	}
	for _, index := range applyPaperGradesToWrongBookItems(items, book, gradeItems, now) {
		if err := tx.Save(&items[index]).Error; err != nil {
			return err
		}
	}
	return nil
}

func applyPaperGradesToWrongBookItems(
	items []model.WrongBookItem,
	book model.WrongBook,
	gradeItems []dto.PaperGradeQuestionVO,
	now time.Time,
) []int {
	applied := make(map[int64]struct{}, len(gradeItems))
	changed := make([]int, 0, len(gradeItems))
	for _, gradeItem := range gradeItems {
		if !paperGradeUpdatesWrongBookReview(gradeItem) {
			continue
		}
		for _, index := range wrongBookReviewTargetIndexes(items, gradeItem.QuestionID) {
			if _, exists := applied[items[index].ID]; exists {
				continue
			}
			applyWrongBookReviewResult(&items[index], book, gradeItem.Correct, now)
			applied[items[index].ID] = struct{}{}
			changed = append(changed, index)
		}
	}
	return changed
}

func wrongBookReviewTargetIndexes(items []model.WrongBookItem, questionID int64) []int {
	seedIndex := -1
	for index := range items {
		if items[index].ID == questionID {
			seedIndex = index
			break
		}
	}
	if seedIndex < 0 {
		return nil
	}
	seedKey := wrongBookItemContentKey(items[seedIndex])
	if seedKey == "" {
		return []int{seedIndex}
	}
	targets := make([]int, 0, 1)
	for index := range items {
		if wrongBookItemContentKey(items[index]) == seedKey {
			targets = append(targets, index)
		}
	}
	return targets
}

func paperGradeUpdatesWrongBookReview(gradeItem dto.PaperGradeQuestionVO) bool {
	return gradeItem.Confidence >= 60 && strings.TrimSpace(gradeItem.RecognizedAnswer) != ""
}

func (s *WrongBookService) createReviewPaper(
	userID int64,
	book model.WrongBook,
	items []model.WrongBookItem,
	includeAnswerSheet bool,
) ([]byte, string, int64, error) {
	questions := paperQuestionsInRenderOrder(wrongBookPaperQuestions(items))
	paperCode, err := generatePaperCode()
	if err != nil {
		return nil, "", 0, err
	}
	data, err := buildPaperPDF(book.Name+"错题复习卷", "", questions, paperBuildOptions{
		IncludeAnswerSheet: includeAnswerSheet,
		PaperCode:          paperCode,
	})
	if err != nil {
		return nil, "", 0, err
	}
	questionIDs := make([]int64, 0, len(questions))
	for _, question := range questions {
		questionIDs = append(questionIDs, question.ID)
	}
	paper, err := createPaperExam(
		userID,
		0,
		paperSourceWrongBook,
		book.ID,
		book.Name+"错题复习卷",
		paperCode,
		questionIDs,
		questions,
		map[int64]float64{},
		0,
		false,
	)
	if err != nil {
		return nil, "", 0, err
	}
	return data, paperCode, paper.ID, nil
}

func buildCustomWrongBookPDF(
	book model.WrongBook,
	items []model.WrongBookItem,
	includeAnswerSheet bool,
	paperCode string,
) ([]byte, error) {
	questions := paperQuestionsInRenderOrder(wrongBookPaperQuestions(items))
	return buildPaperPDF(book.Name+"错题复习卷", "", questions, paperBuildOptions{
		IncludeAnswerSheet: includeAnswerSheet,
		PaperCode:          paperCode,
	})
}

func wrongBookPaperQuestions(items []model.WrongBookItem) []dto.BankQuestionVO {
	questions := make([]dto.BankQuestionVO, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		title := strings.TrimSpace(item.QuestionTitle)
		imageURLs := parseStringSlice(item.ImageURLsJSON)
		options := cleanOptionList(parseStringSlice(item.OptionsJSON))
		useOriginalImage := wrongBookItemUsesOriginalImage(item, options, imageURLs)
		if useOriginalImage {
			title = ""
			options = nil
		} else if !useOriginalImage && item.SourceType == wrongBookSourceAI {
			imageURLs = nil
		}
		for _, imageURL := range imageURLs {
			if imageURL != "" && !strings.Contains(title, imageURL) {
				if title != "" {
					title += "\n\n"
				}
				title += "![](" + imageURL + ")"
			}
		}
		if strings.TrimSpace(title) == "" {
			title = "未命名题目"
		}
		questionType := strings.TrimSpace(item.QuestionType)
		if questionType == "" {
			questionType = "open"
		}
		question := dto.BankQuestionVO{
			ID:       item.ID,
			Title:    title,
			Type:     questionType,
			Chapter:  item.QuestionChapter,
			Options:  options,
			Answer:   item.Answer,
			Analysis: item.Analysis,
		}
		key := wrongBookPaperQuestionKey(question)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		questions = append(questions, question)
	}
	return questions
}

func wrongBookPaperQuestionKey(question dto.BankQuestionVO) string {
	normalize := func(value string) string {
		return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(value)), ""))
	}
	parts := []string{normalizeQuestionType(question.Type), normalize(question.Title)}
	for _, option := range cleanOptionList(question.Options) {
		parts = append(parts, normalize(option))
	}
	return strings.Join(parts, "\x00")
}

func aiQuestionUsesOriginalImage(question dto.AIQuestionDraftVO, imageCount int) bool {
	if imageCount == 0 {
		return false
	}
	return !aiQuestionOCRTextLooksComplete(question.Title, question.Type, question.Options) ||
		aiQuestionRequiresImage(question.Title)
}

func wrongBookItemUsesOriginalImage(
	item model.WrongBookItem,
	options []string,
	imageURLs []string,
) bool {
	if item.SourceType != wrongBookSourceAI || len(imageURLs) == 0 {
		return false
	}
	if item.ImageChoiceManual {
		return item.UseOriginalImage != nil && *item.UseOriginalImage
	}
	return !aiQuestionOCRTextLooksComplete(item.QuestionTitle, item.QuestionType, options) ||
		aiQuestionRequiresImage(item.QuestionTitle)
}

func aiQuestionOCRTextLooksComplete(title, questionType string, options []string) bool {
	title = strings.TrimSpace(title)
	plainTitle := stripPaperText(title)
	if len([]rune(plainTitle)) < 6 {
		return false
	}
	lowerTitle := strings.ToLower(plainTitle)
	for _, marker := range []string{
		"[无法识别]", "（无法识别）", "无法识别", "看不清", "文字模糊", "公式缺失", "选项缺失", "内容不完整", "ocr失败",
	} {
		if strings.Contains(lowerTitle, strings.ToLower(marker)) {
			return false
		}
	}
	typeName := normalizeQuestionType(questionType)
	if (typeName == "single" || typeName == "multi") && len(cleanOptionList(options)) < 2 {
		return false
	}
	if (strings.Contains(title, "\\") || strings.Contains(title, "$")) && !paperMathSyntaxBalanced(title) {
		return false
	}
	return true
}

func aiQuestionRequiresImage(title string) bool {
	if paperMarkdownImagePattern.MatchString(title) {
		return true
	}
	plainTitle := stripPaperText(strings.TrimSpace(title))
	for _, imageReference := range []string{
		"根据下图", "根据图中", "观察下图", "如图所示", "图中所示", "见下图", "题图", "拓扑图", "电路图", "逻辑图", "流程图", "状态图", "时序图", "波形图", "结构图", "示意图",
	} {
		if strings.Contains(plainTitle, imageReference) {
			return true
		}
	}
	return false
}

func paperMathSyntaxBalanced(value string) bool {
	braceDepth := 0
	for _, char := range value {
		switch char {
		case '{':
			braceDepth++
		case '}':
			braceDepth--
			if braceDepth < 0 {
				return false
			}
		}
	}
	if braceDepth != 0 {
		return false
	}
	if strings.Count(value, "$$")%2 != 0 {
		return false
	}
	withoutDisplayMath := strings.ReplaceAll(value, "$$", "")
	return strings.Count(withoutDisplayMath, "$")%2 == 0 &&
		strings.Count(value, "\\begin{") == strings.Count(value, "\\end{") &&
		strings.Count(value, "\\(") == strings.Count(value, "\\)") &&
		strings.Count(value, "\\[") == strings.Count(value, "\\]")
}

func (s *WrongBookService) DeleteItem(userID, bookID, itemID int64) error {
	book, err := s.ensureBookOwner(userID, bookID)
	if err != nil {
		return err
	}
	result := wrongBookItemsForOwnedBook(repository.DB, *book).Where("id = ?", itemID).
		Delete(&model.WrongBookItem{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("错题不存在")
	}
	return nil
}

// bookID=0 clears every owned book, while keeping names and reminder settings.
func (s *WrongBookService) ClearItems(userID, bookID int64) (*dto.BulkDeleteResultVO, error) {
	if userID <= 0 || bookID < 0 {
		return nil, errors.New("请求参数错误")
	}
	var count int64
	err := repository.DB.Transaction(func(tx *gorm.DB) error {
		var books []model.WrongBook
		query := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID)
		if bookID > 0 {
			query = query.Where("id = ?", bookID)
		}
		if err := query.Order("id").Find(&books).Error; err != nil {
			return err
		}
		if bookID > 0 && len(books) == 0 {
			return errors.New("错题本不存在或无权限")
		}
		if len(books) == 0 {
			return nil
		}
		ids := make([]int64, 0, len(books))
		includesDefault := bookID == 0
		for _, book := range books {
			ids = append(ids, book.ID)
			includesDefault = includesDefault || book.IsDefault
		}
		var questionIDs []int64
		if err := tx.Model(&model.WrongBookItem{}).Where("wrong_book_id IN ? AND question_id IS NOT NULL", ids).Pluck("question_id", &questionIDs).Error; err != nil {
			return err
		}
		result := tx.Where("wrong_book_id IN ?", ids).Delete(&model.WrongBookItem{})
		if result.Error != nil {
			return result.Error
		}
		count = result.RowsAffected
		if err := dismissClearedWrongQuestions(tx, userID, questionIDs, includesDefault); err != nil {
			return err
		}
		return tx.Model(&model.WrongBook{}).Where("id IN ? AND user_id = ?", ids, userID).Update("cleared_at", time.Now()).Error
	})
	if err != nil {
		return nil, err
	}
	return &dto.BulkDeleteResultVO{DeletedCount: count}, nil
}

func dismissClearedWrongQuestions(tx *gorm.DB, userID int64, questionIDs []int64, includeLegacy bool) error {
	if !includeLegacy && len(questionIDs) == 0 {
		return nil
	}
	remaining := tx.Model(&model.WrongBookItem{}).Select("question_id").Where("user_id = ? AND question_id IS NOT NULL", userID)
	progress := tx.Model(&model.UserQuestionProgress{}).Where("user_id = ? AND question_id NOT IN (?)", userID, remaining)
	bookmarks := tx.Where("user_id = ? AND question_id NOT IN (?)", userID, remaining)
	if !includeLegacy {
		progress = progress.Where("question_id IN ?", questionIDs)
		bookmarks = bookmarks.Where("question_id IN ?", questionIDs)
	}
	// Keep the previous answer, correctness, and activity timestamps intact.
	if err := progress.UpdateColumn("wrong_book_dismissed", true).Error; err != nil {
		return err
	}
	return bookmarks.Delete(&model.UserWrongQuestionBookmark{}).Error
}

func (s *WrongBookService) UpdateItem(
	userID, bookID, itemID int64,
	req dto.UpdateWrongBookItemRequest,
) (*dto.WrongBookItemVO, error) {
	book, err := s.ensureBookOwner(userID, bookID)
	if err != nil {
		return nil, err
	}
	var item model.WrongBookItem
	if err := wrongBookItemsForOwnedBook(repository.DB, *book).Where("id = ?", itemID).
		First(&item).Error; err != nil {
		return nil, errors.New("错题不存在")
	}
	if err := applyWrongBookItemContentEdit(&item, req); err != nil {
		return nil, err
	}
	if err := repository.DB.Model(&item).Updates(map[string]interface{}{
		"question_title":      item.QuestionTitle,
		"question_type":       item.QuestionType,
		"question_chapter":    item.QuestionChapter,
		"options_json":        item.OptionsJSON,
		"answer":              item.Answer,
		"analysis":            item.Analysis,
		"use_original_image":  item.UseOriginalImage,
		"image_choice_manual": true,
	}).Error; err != nil {
		return nil, err
	}
	return s.buildItemVO(item, time.Now())
}

func applyWrongBookItemContentEdit(item *model.WrongBookItem, req dto.UpdateWrongBookItemRequest) error {
	if item.SourceType != wrongBookSourceAI || item.BankID != nil || item.QuestionID != nil {
		return errors.New("题库关联错题请到题库的题目管理中修改")
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return errors.New("请输入题干")
	}
	if len([]rune(title)) > 20000 {
		return errors.New("题干不能超过 20000 个字符")
	}
	questionType, err := validateEditableWrongBookQuestionType(req.Type)
	if err != nil {
		return err
	}
	chapter := truncateWrongBookRunes(strings.TrimSpace(req.Chapter), 128)
	options := cleanOptionList(req.Options)
	if len(options) > 20 {
		return errors.New("选项不能超过 20 个")
	}
	for _, option := range options {
		if len([]rune(option)) > 4000 {
			return errors.New("单个选项不能超过 4000 个字符")
		}
	}
	switch questionType {
	case "single", "multi":
		if len(options) < 2 {
			return errors.New("选择题至少需要 2 个选项")
		}
	case "judge":
		if len(options) < 2 {
			options = []string{"正确", "错误"}
		}
	default:
		options = []string{}
	}
	storedImages := parseStringSlice(item.ImageURLsJSON)
	useOriginalImage := req.UseOriginalImage && len(storedImages) > 0

	item.QuestionTitle = title
	item.QuestionType = questionType
	item.QuestionChapter = chapter
	item.OptionsJSON = marshalStringSlice(options)
	item.Answer = strings.TrimSpace(req.Answer)
	item.Analysis = strings.TrimSpace(req.Analysis)
	item.UseOriginalImage = &useOriginalImage
	item.ImageChoiceManual = true
	return nil
}

func validateEditableWrongBookQuestionType(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "single", "multi", "judge", "blank", "open":
		return strings.ToLower(strings.TrimSpace(value)), nil
	default:
		return "", errors.New("请选择正确的题型")
	}
}

func (s *WrongBookService) MoveItem(userID, sourceBookID, itemID, targetBookID int64) (*dto.WrongBookItemVO, error) {
	if sourceBookID == targetBookID {
		return nil, errors.New("题目已在当前错题本中")
	}
	sourceBook, err := s.ensureBookOwner(userID, sourceBookID)
	if err != nil {
		return nil, err
	}
	targetBook, err := s.ensureBookOwner(userID, targetBookID)
	if err != nil {
		return nil, err
	}

	var moved model.WrongBookItem
	err = repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := wrongBookItemsForOwnedBook(tx, *sourceBook).Where("id = ?", itemID).
			First(&moved).Error; err != nil {
			return errors.New("错题不存在")
		}
		if moved.QuestionID != nil {
			var existing model.WrongBookItem
			err := tx.Unscoped().Where("wrong_book_id = ? AND question_id = ?", targetBookID, *moved.QuestionID).
				First(&existing).Error
			if err == nil {
				if !existing.DeletedAt.Valid {
					return errors.New("目标错题本已包含这道题")
				}
				if err := tx.Unscoped().Delete(&existing).Error; err != nil {
					return err
				}
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
		}
		applyWrongBookMove(&moved, *targetBook, time.Now())
		return tx.Save(&moved).Error
	})
	if err != nil {
		return nil, err
	}
	return s.buildItemVO(moved, time.Now())
}

func (s *WrongBookService) ReviewItem(userID, bookID, itemID int64, correct bool) (*dto.WrongBookItemVO, error) {
	book, err := s.ensureBookOwner(userID, bookID)
	if err != nil {
		return nil, err
	}
	var item model.WrongBookItem
	if err := wrongBookItemsForOwnedBook(repository.DB, *book).Where("id = ?", itemID).First(&item).Error; err != nil {
		return nil, errors.New("错题不存在")
	}
	applyWrongBookReviewResult(&item, *book, correct, time.Now())
	if err := repository.DB.Save(&item).Error; err != nil {
		return nil, err
	}
	return s.buildItemVO(item, time.Now())
}

func (s *WrongBookService) RecordQuestionResult(userID, bankID, questionID int64, correct bool) error {
	question, err := DefaultBankService.getBankQuestion(bankID, questionID)
	if err != nil {
		return err
	}
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		return s.recordQuestionResult(tx, userID, question, correct)
	})
}

// Share the submission transaction so a failed review update cannot leave a
// committed answer behind while the client is told its submission failed.
func (s *WrongBookService) recordQuestionResult(tx *gorm.DB, userID int64, question model.QuestionItem, correct bool) error {
	now := time.Now()
	if !correct {
		book, err := s.ensureDefaultBookWithDB(tx, userID)
		if err != nil {
			return err
		}
		if _, err := s.upsertLinkedQuestion(tx, userID, *book, question, wrongBookSourceAutomatic, true); err != nil {
			return err
		}
	}

	var items []model.WrongBookItem
	if err := tx.
		Where("user_id = ? AND bank_id = ? AND question_id = ?", userID, question.BankID, question.ID).
		Find(&items).Error; err != nil {
		return err
	}
	for index := range items {
		var book model.WrongBook
		if err := tx.Where("id = ? AND user_id = ?", items[index].WrongBookID, userID).First(&book).Error; err != nil {
			return err
		}
		applyWrongBookReviewResult(&items[index], book, correct, now)
		if err := tx.Save(&items[index]).Error; err != nil {
			return err
		}
	}
	return nil
}
func (s *WrongBookService) AIHistory(userID, bookID int64) ([]dto.WrongBookAIMessageVO, error) {
	if _, err := s.ensureBookOwner(userID, bookID); err != nil {
		return nil, err
	}
	var messages []model.WrongBookAIMessage
	if err := repository.DB.Where("wrong_book_id = ? AND user_id = ?", bookID, userID).
		Order("created_at asc, id asc").Find(&messages).Error; err != nil {
		return nil, err
	}
	result := make([]dto.WrongBookAIMessageVO, 0, len(messages))
	for _, message := range messages {
		result = append(result, dto.WrongBookAIMessageVO{
			ID:        message.ID,
			Role:      strings.ToLower(message.RoleType),
			Content:   message.Content,
			ImageURLs: parseStringSlice(message.ImageURLsJSON),
			CreatedAt: message.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return result, nil
}

func (s *WrongBookService) AIAdd(
	ctx context.Context,
	userID, bookID int64,
	message string,
	files []*multipart.FileHeader,
) (*dto.WrongBookAIAddVO, error) {
	book, err := s.ensureBookOwner(userID, bookID)
	if err != nil {
		return nil, err
	}
	message = strings.TrimSpace(message)
	if message == "" && len(files) == 0 {
		return nil, errors.New("请输入错题内容或上传题图")
	}
	if len(files) > 6 {
		return nil, errors.New("每次最多上传 6 张题图")
	}
	imageParts, warnings, err := readAIImportFiles(files, "question")
	if err != nil {
		return nil, err
	}
	for _, part := range imageParts {
		if !strings.HasPrefix(part.MIME, "image/") {
			return nil, errors.New("AI 错题录入仅支持图片附件")
		}
	}
	if message == "" && len(imageParts) == 0 {
		return nil, errors.New("没有可识别的题图")
	}
	return s.importWrongBookParts(ctx, userID, *book, message, imageParts, warnings, false)
}

func (s *WrongBookService) importWrongBookParts(ctx context.Context, userID int64, ownedBook model.WrongBook, message string, imageParts []aiImportFilePart, warnings []string, allowPhotoFallback bool) (*dto.WrongBookAIAddVO, error) {
	book := &ownedBook
	bookID := book.ID
	if userID <= 0 || userID != book.UserID || bookID <= 0 {
		return nil, errors.New("错题本不存在或无权限")
	}
	var history []model.WrongBookAIMessage
	if err := repository.DB.Where("wrong_book_id = ? AND user_id = ?", bookID, userID).
		Order("id desc").Limit(wrongBookAIHistoryLimit).Find(&history).Error; err != nil {
		return nil, err
	}
	for left, right := 0, len(history)-1; left < right; left, right = left+1, right-1 {
		history[left], history[right] = history[right], history[left]
	}
	// Reserve time for storage and the receipt if OCR is unavailable. Only
	// the bot explicitly opts in; a failed Web API import remains an error.
	ocrCtx := ctx
	if allowPhotoFallback && len(imageParts) > 0 {
		var cancel context.CancelFunc
		ocrCtx, cancel = context.WithTimeout(ctx, 4*time.Minute)
		defer cancel()
	}
	questions, ocrErr := DefaultAiService.ParseWrongBookQuestions(ocrCtx, message, imageParts, history)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	photoOnly := ocrErr != nil
	if ocrErr != nil {
		if !allowPhotoFallback || len(imageParts) == 0 {
			return nil, &wrongImportError{stage: "ocr", cause: ocrErr}
		}
		questions = nil
	}

	preparedImageURLs := make(map[string][]string, len(questions))
	imageURLs := make([]string, 0, len(imageParts))
	for _, part := range imageParts {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var key string
		if photoOnly {
			question := pendingPhotoDraft(part.Data)
			key = wrongBookAIQuestionKey(question)
			if _, duplicate := preparedImageURLs[key]; duplicate {
				continue
			}
			questions = append(questions, question)
		}
		uploaded, err := DefaultStorageService.UploadImageData(userID, part.Name, part.MIME, part.Data)
		if err != nil {
			return nil, &wrongImportError{stage: "storage", cause: fmt.Errorf("题图保存失败: %w", err)}
		}
		imageURLs = append(imageURLs, uploaded.URL)
		if photoOnly {
			preparedImageURLs[key] = []string{uploaded.URL}
		}
	}
	imageJSON := marshalStringSlice(imageURLs)
	userContent := message
	if userContent == "" {
		userContent = fmt.Sprintf("上传了 %d 张题图，请帮我记录错题。", len(imageURLs))
	}
	imageWarnings := make([]string, 0)
	for _, question := range questions {
		if photoOnly {
			// Keep the exact original. A single photo can contain multiple
			// questions, so never guess crop regions, answers or question count.
			break
		}
		var urls []string
		if aiQuestionUsesOriginalImage(question, len(imageParts)) {
			var questionWarnings []string
			urls, questionWarnings = s.prepareAIQuestionImageURLs(userID, question, imageParts, imageURLs)
			imageWarnings = append(imageWarnings, questionWarnings...)
		}
		preparedImageURLs[wrongBookAIQuestionKey(question)] = urls
	}

	affected := make([]model.WrongBookItem, 0, len(questions))
	reply := ""
	if err := repository.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialize simultaneous Web/QQ/Weixin imports for this book. Refresh
		// its schedule after OCR and do not write into a deleted book.
		var current model.WrongBook
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND user_id = ?", bookID, userID).First(&current).Error; err != nil {
			return err
		}
		book = &current
		var existingItems []model.WrongBookItem
		if err := tx.Unscoped().Where("wrong_book_id = ?", bookID).Find(&existingItems).Error; err != nil {
			return err
		}
		plan := planWrongBookAIImport(questions, existingItems)
		replyWarnings := append([]string(nil), warnings...)
		replyWarnings = append(replyWarnings, imageWarnings...)
		if plan.MergedCount > 0 {
			replyWarnings = append(replyWarnings, fmt.Sprintf("已合并 %d 条重复识别结果", plan.MergedCount))
		}
		reply = buildWrongBookAIReply(plan.NewQuestions, len(plan.RefreshItems), replyWarnings)
		if photoOnly {
			reply = fmt.Sprintf("%s（%d 张）。%s", pendingReply, len(questions), botOCRReason(ocrErr))
		}

		userMessage := model.WrongBookAIMessage{WrongBookID: bookID, UserID: userID, RoleType: "user", Content: userContent, ImageURLsJSON: imageJSON}
		if err := tx.Create(&userMessage).Error; err != nil {
			return err
		}
		now := time.Now()
		for index := range plan.RefreshItems {
			refreshWrongBookCycle(&plan.RefreshItems[index], *book, now)
			if err := saveRefreshedWrongBookItem(tx, &plan.RefreshItems[index]); err != nil {
				return err
			}
			affected = append(affected, plan.RefreshItems[index])
		}
		for _, question := range plan.NewQuestions {
			useOriginalImage, questionImageURLs := true, preparedImageURLs[wrongBookAIQuestionKey(question)]
			if !photoOnly {
				useOriginalImage, questionImageURLs = wrongBookStoredQuestionImages(question, len(imageParts), preparedImageURLs, imageURLs)
			}
			item := model.WrongBookItem{
				WrongBookID:       bookID,
				UserID:            userID,
				SourceType:        wrongBookSourceAI,
				QuestionTitle:     strings.TrimSpace(question.Title),
				QuestionType:      normalizeQuestionType(question.Type),
				QuestionChapter:   strings.TrimSpace(question.Chapter),
				OptionsJSON:       marshalStringSlice(cleanOptionList(question.Options)),
				Answer:            strings.TrimSpace(question.Answer),
				Analysis:          strings.TrimSpace(question.Analysis),
				ImageURLsJSON:     marshalStringSlice(questionImageURLs),
				UseOriginalImage:  &useOriginalImage,
				ImageChoiceManual: photoOnly,
				NextReviewAt:      firstWrongBookReviewAt(*book, now),
			}
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
			affected = append(affected, item)
		}
		if photoOnly {
			if len(affected) == 0 {
				return errors.New("未保存题图")
			}
			ids := make([]string, 0, len(affected))
			for _, item := range affected {
				ids = append(ids, fmt.Sprintf("#%d", item.ID))
			}
			reply += "\n编号：" + strings.Join(ids, "、") + "。恢复后发「补识别 " + ids[0] + "」，无需重发图片。"
		}
		assistantMessage := model.WrongBookAIMessage{WrongBookID: bookID, UserID: userID, RoleType: "assistant", Content: reply}
		return tx.Create(&assistantMessage).Error
	}); err != nil {
		return nil, err
	}

	createdVOs := make([]dto.WrongBookItemVO, 0, len(affected))
	for _, item := range affected {
		vo, err := s.buildItemVO(item, time.Now())
		if err != nil {
			return nil, err
		}
		createdVOs = append(createdVOs, *vo)
	}
	return &dto.WrongBookAIAddVO{Reply: reply, CreatedItems: createdVOs}, nil
}

func buildWrongBookAIReply(questions []dto.AIQuestionDraftVO, refreshedCount int, warnings []string) string {
	intro := fmt.Sprintf("已新增 **%d 道错题**。", len(questions))
	if refreshedCount > 0 {
		intro = fmt.Sprintf("已新增 **%d 道错题**，并刷新 **%d 道已有错题**的复习周目。", len(questions), refreshedCount)
	} else if len(questions) == 0 {
		intro = "本次没有新增错题。"
	}
	lines := []string{intro}
	for index, question := range questions {
		lines = append(lines, fmt.Sprintf("%d. %s", index+1, truncateWrongBookRunes(strings.TrimSpace(question.Title), 80)))
	}
	if len(warnings) > 0 {
		lines = append(lines, "", "提示："+strings.Join(warnings, "；"))
	}
	return strings.Join(lines, "\n")
}

type wrongBookAIImportPlan struct {
	NewQuestions []dto.AIQuestionDraftVO
	RefreshItems []model.WrongBookItem
	MergedCount  int
}

func planWrongBookAIImport(
	questions []dto.AIQuestionDraftVO,
	existingItems []model.WrongBookItem,
) wrongBookAIImportPlan {
	existingByKey := make(map[string]model.WrongBookItem, len(existingItems))
	for _, item := range existingItems {
		key := wrongBookItemContentKey(item)
		if key == "" {
			continue
		}
		current, exists := existingByKey[key]
		if !exists || preferWrongBookDuplicate(item, current) {
			existingByKey[key] = item
		}
	}
	plan := wrongBookAIImportPlan{
		NewQuestions: make([]dto.AIQuestionDraftVO, 0, len(questions)),
		RefreshItems: make([]model.WrongBookItem, 0, len(questions)),
	}
	seen := make(map[string]struct{}, len(questions))
	for _, question := range questions {
		question.Title = strings.TrimSpace(question.Title)
		question.Type = normalizeQuestionType(question.Type)
		question.Options = cleanOptionList(question.Options)
		key := wrongBookAIQuestionKey(question)
		if _, duplicatedInBatch := seen[key]; duplicatedInBatch {
			plan.MergedCount++
			continue
		}
		seen[key] = struct{}{}
		if existing, exists := existingByKey[key]; exists {
			plan.RefreshItems = append(plan.RefreshItems, existing)
			continue
		}
		plan.NewQuestions = append(plan.NewQuestions, question)
	}
	return plan
}

func wrongBookAIQuestionKey(question dto.AIQuestionDraftVO) string {
	return wrongBookPaperQuestionKey(dto.BankQuestionVO{
		Title:   strings.TrimSpace(question.Title),
		Type:    normalizeQuestionType(question.Type),
		Options: cleanOptionList(question.Options),
	})
}

func wrongBookStoredQuestionImages(
	question dto.AIQuestionDraftVO,
	imageCount int,
	preparedImageURLs map[string][]string,
	originalImageURLs []string,
) (bool, []string) {
	useOriginalImage := aiQuestionUsesOriginalImage(question, imageCount)
	if !useOriginalImage {
		return false, nil
	}
	imageURLs := preparedImageURLs[wrongBookAIQuestionKey(question)]
	if len(imageURLs) == 0 {
		imageURLs = originalImageURLs
	}
	return true, append([]string(nil), imageURLs...)
}

func wrongBookItemContentKey(item model.WrongBookItem) string {
	if strings.TrimSpace(item.QuestionTitle) == "" {
		return ""
	}
	return wrongBookPaperQuestionKey(dto.BankQuestionVO{
		Title:   item.QuestionTitle,
		Type:    item.QuestionType,
		Options: parseStringSlice(item.OptionsJSON),
	})
}

func preferWrongBookDuplicate(candidate, current model.WrongBookItem) bool {
	if candidate.DeletedAt.Valid != current.DeletedAt.Valid {
		return !candidate.DeletedAt.Valid
	}
	if !candidate.CreatedAt.Equal(current.CreatedAt) {
		return candidate.CreatedAt.After(current.CreatedAt)
	}
	return candidate.ID > current.ID
}

func marshalStringSlice(values []string) string {
	data, _ := json.Marshal(values)
	return string(data)
}

func (s *WrongBookService) ensureDefaultBook(userID int64) (*model.WrongBook, error) {
	return s.ensureDefaultBookWithDB(repository.DB, userID)
}

func (s *WrongBookService) ensureDefaultBookWithDB(db *gorm.DB, userID int64) (*model.WrongBook, error) {
	key := fmt.Sprintf("user:%d", userID)
	var book model.WrongBook
	query := db.Where("user_id = ? AND default_key = ?", userID, key)
	if err := query.First(&book).Error; err == nil {
		return &book, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	var user model.UserAccount
	if err := db.First(&user, userID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}
	reminderEmail := ""
	if isValidEmail(user.Account) {
		reminderEmail = user.Account
	}
	book = model.WrongBook{
		UserID:           userID,
		Name:             "默认错题本",
		Description:      "自动收录答错和主动收藏的题目",
		IsDefault:        true,
		IsImportDefault:  true,
		DefaultKey:       &key,
		ReminderDaysJSON: marshalReminderDays(defaultWrongBookReminderDays),
		ReminderEmail:    reminderEmail,
	}
	if err := db.Create(&book).Error; err == nil {
		return &book, nil
	} else if retryErr := query.First(&book).Error; retryErr != nil {
		return nil, err
	}
	return &book, nil
}

func (s *WrongBookService) ensureDefaultImportBook(userID int64) (*model.WrongBook, error) {
	defaultBook, err := s.ensureDefaultBook(userID)
	if err != nil {
		return nil, err
	}
	var book model.WrongBook
	if err := repository.DB.Where("user_id = ? AND is_import_default = ?", userID, true).
		Order("updated_at desc, id desc").First(&book).Error; err == nil {
		return &book, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if err := repository.DB.Model(&model.WrongBook{}).
		Where("id = ? AND user_id = ?", defaultBook.ID, userID).
		Update("is_import_default", true).Error; err != nil {
		return nil, err
	}
	defaultBook.IsImportDefault = true
	return defaultBook, nil
}

func (s *WrongBookService) ensureCaptureBook(userID int64, source string) (*model.WrongBook, error) {
	if wrongBookCaptureUsesSystemBook(source) {
		return s.ensureDefaultBook(userID)
	}
	return s.ensureDefaultImportBook(userID)
}

func wrongBookCaptureUsesSystemBook(source string) bool {
	return source == wrongBookSourceAutomatic || source == wrongBookSourceManual
}

func setDefaultImportBook(db *gorm.DB, userID, bookID int64) error {
	if err := db.Model(&model.WrongBook{}).
		Where("user_id = ? AND is_import_default = ?", userID, true).
		Update("is_import_default", false).Error; err != nil {
		return err
	}
	return db.Model(&model.WrongBook{}).
		Where("id = ? AND user_id = ?", bookID, userID).
		Update("is_import_default", true).Error
}

func (s *WrongBookService) ensureBookOwner(userID, bookID int64) (*model.WrongBook, error) {
	var book model.WrongBook
	if err := repository.DB.Where("id = ? AND user_id = ?", bookID, userID).First(&book).Error; err != nil {
		return nil, errors.New("错题本不存在或无权限")
	}
	return &book, nil
}

func (s *WrongBookService) syncLegacyItems(userID int64, book *model.WrongBook) error {
	type legacyKey struct{ BankID, QuestionID int64 }
	sources := make(map[legacyKey]string)
	var relocatedQuestionIDs []int64
	if err := repository.DB.Unscoped().Model(&model.WrongBookItem{}).
		Where("user_id = ? AND wrong_book_id <> ? AND question_id IS NOT NULL", userID, book.ID).
		Pluck("question_id", &relocatedQuestionIDs).Error; err != nil {
		return err
	}
	relocated := make(map[int64]struct{}, len(relocatedQuestionIDs))
	for _, questionID := range relocatedQuestionIDs {
		relocated[questionID] = struct{}{}
	}
	var progresses []model.UserQuestionProgress
	progressQuery := repository.DB.Where("user_id = ? AND completed = ? AND correct_flag = ? AND wrong_book_dismissed = ?", userID, true, false, false)
	if book.ClearedAt != nil {
		progressQuery = progressQuery.Where("updated_at > ?", *book.ClearedAt)
	}
	if err := progressQuery.Find(&progresses).Error; err != nil {
		return err
	}
	for _, progress := range progresses {
		sources[legacyKey{progress.BankID, progress.QuestionID}] = wrongBookSourceAutomatic
	}
	var bookmarks []model.UserWrongQuestionBookmark
	bookmarkQuery := repository.DB.Where("user_id = ?", userID)
	if book.ClearedAt != nil {
		bookmarkQuery = bookmarkQuery.Where("updated_at > ?", *book.ClearedAt)
	}
	if err := bookmarkQuery.Find(&bookmarks).Error; err != nil {
		return err
	}
	for _, bookmark := range bookmarks {
		sources[legacyKey{bookmark.BankID, bookmark.QuestionID}] = wrongBookSourceManual
	}
	for key, source := range sources {
		if _, movedToCustomBook := relocated[key.QuestionID]; movedToCustomBook {
			continue
		}
		question, err := DefaultBankService.getBankQuestion(key.BankID, key.QuestionID)
		if err != nil {
			continue
		}
		if _, err := s.upsertLinkedQuestion(repository.DB, userID, *book, question, source, false); err != nil {
			return err
		}
	}
	return nil
}

func (s *WrongBookService) upsertLinkedQuestion(
	tx *gorm.DB,
	userID int64,
	book model.WrongBook,
	question model.QuestionItem,
	source string,
	reactivate bool,
) (*model.WrongBookItem, error) {
	var item model.WrongBookItem
	err := tx.Unscoped().Where("wrong_book_id = ? AND question_id = ?", book.ID, question.ID).First(&item).Error
	if err == nil {
		ownerChanged := item.UserID != book.UserID
		item.UserID = book.UserID
		if !reactivate {
			if ownerChanged {
				if err := tx.Unscoped().Model(&item).Update("user_id", book.UserID).Error; err != nil {
					return nil, err
				}
			}
			return &item, nil
		}
		item.SourceType = source
		item.BankID = &question.BankID
		item.QuestionID = &question.ID
		item.QuestionTitle = question.QuestionTitle
		item.QuestionType = question.QuestionType
		item.QuestionChapter = question.QuestionChapter
		item.OptionsJSON = question.QuestionOptionsJSON
		item.Answer = question.CorrectAnswer
		item.Analysis = question.QuestionAnalysis
		refreshWrongBookCycle(&item, book, time.Now())
		if err := saveRefreshedWrongBookItem(tx, &item); err != nil {
			return nil, err
		}
		return &item, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	bankID := question.BankID
	questionID := question.ID
	item = model.WrongBookItem{
		WrongBookID:     book.ID,
		UserID:          userID,
		BankID:          &bankID,
		QuestionID:      &questionID,
		SourceType:      source,
		QuestionTitle:   question.QuestionTitle,
		QuestionType:    question.QuestionType,
		QuestionChapter: question.QuestionChapter,
		OptionsJSON:     question.QuestionOptionsJSON,
		Answer:          question.CorrectAnswer,
		Analysis:        question.QuestionAnalysis,
		NextReviewAt:    firstWrongBookReviewAt(book, time.Now()),
	}
	if err := tx.Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// refreshWrongBookCycle treats adding an existing question as starting a new
// review round while preserving the original wrong-book item identity.
func refreshWrongBookCycle(item *model.WrongBookItem, book model.WrongBook, now time.Time) {
	item.UserID = book.UserID
	item.ReviewStage = 0
	item.Mastered = false
	item.NextReviewAt = firstWrongBookReviewAt(book, now)
	item.LastReviewedAt = nil
	item.LastResult = nil
	item.ReminderSentAt = nil
	item.CreatedAt = now
	item.DeletedAt = gorm.DeletedAt{}
}

func saveRefreshedWrongBookItem(tx *gorm.DB, item *model.WrongBookItem) error {
	if err := tx.Unscoped().Save(item).Error; err != nil {
		return err
	}
	// CreatedAt is create-only in BaseEntity. A refreshed review round is also
	// the latest add event, so update it explicitly to keep newest-first order.
	return tx.Exec("UPDATE wrong_book_item SET created_at = ? WHERE id = ?", item.CreatedAt, item.ID).Error
}

func applyWrongBookReviewResult(item *model.WrongBookItem, book model.WrongBook, correct bool, now time.Time) {
	item.LastReviewedAt = &now
	item.LastResult = &correct
	item.ReminderSentAt = nil
	if !correct {
		item.ReviewStage = 0
		item.Mastered = false
		item.NextReviewAt = firstWrongBookReviewAt(book, now)
		return
	}

	days := parseReminderDays(book.ReminderDaysJSON)
	if !book.ReminderEnabled || len(days) == 0 || item.ReviewStage+1 >= len(days) {
		item.Mastered = true
		item.NextReviewAt = nil
		return
	}
	item.ReviewStage++
	next := reviewDateAfter(now, days[item.ReviewStage])
	item.NextReviewAt = &next
	item.Mastered = false
}

func applyWrongBookMove(item *model.WrongBookItem, targetBook model.WrongBook, now time.Time) {
	item.WrongBookID = targetBook.ID
	item.UserID = targetBook.UserID
	item.ReviewStage = 0
	item.Mastered = false
	item.ReminderSentAt = nil
	item.NextReviewAt = firstWrongBookReviewAt(targetBook, now)
}

func firstWrongBookReviewAt(book model.WrongBook, now time.Time) *time.Time {
	if !book.ReminderEnabled {
		return nil
	}
	days := parseReminderDays(book.ReminderDaysJSON)
	if len(days) == 0 {
		return nil
	}
	next := reviewDateAfter(now, days[0])
	return &next
}

func reviewDateAfter(now time.Time, days int) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day()+days, 0, 0, 0, 0, now.Location())
}

func (s *WrongBookService) buildBookVO(book model.WrongBook) (*dto.WrongBookVO, error) {
	var activeCount, dueCount, masteredCount int64
	base := wrongBookItemsForOwnedBook(repository.DB.Model(&model.WrongBookItem{}), book)
	if err := base.Where("mastered = ?", false).Count(&activeCount).Error; err != nil {
		return nil, err
	}
	now := time.Now()
	if err := wrongBookItemsForOwnedBook(repository.DB.Model(&model.WrongBookItem{}), book).
		Where("mastered = ? AND next_review_at IS NOT NULL AND next_review_at < ?", false, reminderDueDayEnd(now)).
		Count(&dueCount).Error; err != nil {
		return nil, err
	}
	if err := wrongBookItemsForOwnedBook(repository.DB.Model(&model.WrongBookItem{}), book).
		Where("mastered = ?", true).Count(&masteredCount).Error; err != nil {
		return nil, err
	}
	return &dto.WrongBookVO{
		ID:              book.ID,
		Name:            book.Name,
		Description:     book.Description,
		IsDefault:       book.IsDefault,
		IsImportDefault: book.IsImportDefault,
		ReminderEnabled: book.ReminderEnabled,
		ReminderDays:    parseReminderDays(book.ReminderDaysJSON),
		EmailEnabled:    book.EmailEnabled,
		ReminderEmail:   book.ReminderEmail,
		ItemCount:       activeCount,
		DueCount:        dueCount,
		MasteredCount:   masteredCount,
	}, nil
}

func (s *WrongBookService) buildItemVO(item model.WrongBookItem, now time.Time) (*dto.WrongBookItemVO, error) {
	bankName := ""
	if item.BankID != nil {
		var bank model.QuestionBank
		if err := repository.DB.Select("id", "name").First(&bank, *item.BankID).Error; err == nil {
			bankName = bank.Name
		}
	}
	options := cleanOptionList(parseStringSlice(item.OptionsJSON))
	storedImageURLs := parseStringSlice(item.ImageURLsJSON)
	useOriginalImage := wrongBookItemUsesOriginalImage(item, options, storedImageURLs)
	imageURLs := append([]string(nil), storedImageURLs...)
	if item.SourceType == wrongBookSourceAI && !useOriginalImage {
		imageURLs = []string{}
	}
	return &dto.WrongBookItemVO{
		ID:                item.ID,
		WrongBookID:       item.WrongBookID,
		BankID:            item.BankID,
		QuestionID:        item.QuestionID,
		BankName:          bankName,
		SourceType:        item.SourceType,
		Title:             item.QuestionTitle,
		Type:              normalizeQuestionType(item.QuestionType),
		Chapter:           item.QuestionChapter,
		Options:           options,
		Answer:            item.Answer,
		Analysis:          item.Analysis,
		ImageURLs:         imageURLs,
		HasOriginalImages: len(storedImageURLs) > 0,
		UseOriginalImage:  useOriginalImage,
		ReviewStage:       item.ReviewStage,
		NextReviewAt:      formatOptionalDate(item.NextReviewAt),
		LastReviewedAt:    formatOptionalTime(item.LastReviewedAt),
		LastResult:        item.LastResult,
		Mastered:          item.Mastered,
		ReminderDue:       !item.Mastered && item.NextReviewAt != nil && item.NextReviewAt.Before(reminderDueDayEnd(now)),
		ReminderPending:   !item.Mastered && item.NextReviewAt != nil,
	}, nil
}

func validateWrongBookName(value string) (string, error) {
	name := strings.TrimSpace(value)
	if name == "" {
		return "", errors.New("请输入错题本名称")
	}
	if len([]rune(name)) > 64 {
		return "", errors.New("错题本名称不能超过 64 个字符")
	}
	return name, nil
}

func ensureWrongBookNameAvailable(userID, excludedID int64, name string) error {
	var count int64
	query := repository.DB.Model(&model.WrongBook{}).Where("user_id = ? AND name = ?", userID, name)
	if excludedID > 0 {
		query = query.Where("id <> ?", excludedID)
	}
	if err := query.Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("已存在同名错题本")
	}
	return nil
}

func normalizeReminderDays(values []int) ([]int, error) {
	if len(values) == 0 {
		return append([]int(nil), defaultWrongBookReminderDays...), nil
	}
	seen := make(map[int]struct{}, len(values))
	result := make([]int, 0, len(values))
	for _, value := range values {
		if value <= 0 || value > 3650 {
			return nil, errors.New("复习间隔必须在 1 到 3650 天之间")
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Ints(result)
	return result, nil
}

func marshalReminderDays(values []int) string {
	data, _ := json.Marshal(values)
	return string(data)
}

func parseReminderDays(value string) []int {
	var days []int
	if err := json.Unmarshal([]byte(value), &days); err != nil || len(days) == 0 {
		return append([]int(nil), defaultWrongBookReminderDays...)
	}
	normalized, err := normalizeReminderDays(days)
	if err != nil {
		return append([]int(nil), defaultWrongBookReminderDays...)
	}
	return normalized
}

func parseStringSlice(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	var result []string
	if err := json.Unmarshal([]byte(value), &result); err != nil {
		return []string{}
	}
	if result == nil {
		return []string{}
	}
	return result
}

func validateReminderEmail(enabled bool, value string) (string, error) {
	email := strings.TrimSpace(value)
	if enabled && !isValidEmail(email) {
		return "", errors.New("开启邮件提醒后必须填写有效邮箱")
	}
	if email != "" && !isValidEmail(email) {
		return "", errors.New("提醒邮箱格式不正确")
	}
	return email, nil
}

func isValidEmail(value string) bool {
	address, err := mail.ParseAddress(strings.TrimSpace(value))
	return err == nil && address.Address == strings.TrimSpace(value)
}

func truncateWrongBookRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func formatOptionalTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006-01-02 15:04:05")
}

func formatOptionalDate(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.Format("2006-01-02")
}
