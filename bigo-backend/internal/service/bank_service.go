package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
	"github.com/jung-kurt/gofpdf"
	"gorm.io/gorm"
)

type BankService struct{}

var DefaultBankService = &BankService{}

const maxAIImportFileSize = 8 << 20

type bigoQuestionExportPayload struct {
	Format    string                  `json:"format"`
	Questions []dto.AIQuestionDraftVO `json:"questions"`
}

func (s *BankService) ListBanks(userID int64, filter string) ([]dto.BankVO, error) {
	var banks []model.QuestionBank
	query := repository.DB.Where("owner_user_id = ?", userID)

	if filter == "favorite" {
		query = query.Where("favorite = ?", true)
	}

	if err := query.Find(&banks).Error; err != nil {
		return nil, err
	}

	var results []dto.BankVO

	// Get all subjects and categories for this user to map names
	var subjects []model.CourseSubject
	var categories []model.CourseCategory
	repository.DB.Where("owner_user_id = ?", userID).Find(&subjects)
	repository.DB.Where("owner_user_id = ?", userID).Find(&categories)

	subMap := make(map[int64]string)
	for _, s := range subjects {
		subMap[s.ID] = s.Name
	}
	catMap := make(map[int64]string)
	for _, c := range categories {
		catMap[c.ID] = c.Name
	}

	bankIDs := make([]int64, 0, len(banks))
	for _, b := range banks {
		bankIDs = append(bankIDs, b.ID)
	}
	tagMap := s.listTagsByBankIDs(bankIDs)

	for _, b := range banks {
		results = append(results, dto.BankVO{
			ID:           b.ID,
			Name:         b.Name,
			SubjectID:    b.SubjectID,
			SubjectName:  subMap[b.SubjectID],
			CategoryID:   b.CategoryID,
			CategoryName: catMap[b.CategoryID],
			Description:  b.Description,
			CoverURL:     b.CoverURL,
			Progress:     b.Progress,
			StudiedCount: b.StudiedCount,
			TotalCount:   b.TotalCount,
			Favorite:     b.Favorite,
			NeedReview:   b.NeedReview,
			Tags:         tagMap[b.ID],
			UpdatedAt:    b.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return results, nil
}

func (s *BankService) ListSubjects(userID int64) ([]dto.SubjectVO, error) {
	var subjects []model.CourseSubject
	if err := repository.DB.Where("owner_user_id = ?", userID).Find(&subjects).Error; err != nil {
		return nil, err
	}

	var categories []model.CourseCategory
	if err := repository.DB.Where("owner_user_id = ?", userID).Find(&categories).Error; err != nil {
		return nil, err
	}

	var banks []model.QuestionBank
	if err := repository.DB.Where("owner_user_id = ?", userID).Find(&banks).Error; err != nil {
		return nil, err
	}

	bankIDs := make([]int64, 0, len(banks))
	for _, b := range banks {
		bankIDs = append(bankIDs, b.ID)
	}
	tagMap := s.listTagsByBankIDs(bankIDs)

	catMap := make(map[int64][]dto.BankVO)
	for _, b := range banks {
		catMap[b.CategoryID] = append(catMap[b.CategoryID], dto.BankVO{
			ID:           b.ID,
			Name:         b.Name,
			SubjectID:    b.SubjectID,
			CategoryID:   b.CategoryID,
			Description:  b.Description,
			Progress:     b.Progress,
			StudiedCount: b.StudiedCount,
			TotalCount:   b.TotalCount,
			Tags:         tagMap[b.ID],
		})
	}

	subMap := make(map[int64][]dto.CategoryVO)
	for _, c := range categories {
		subMap[c.SubjectID] = append(subMap[c.SubjectID], dto.CategoryVO{
			ID:          c.ID,
			SubjectID:   c.SubjectID,
			Name:        c.Name,
			Description: c.Description,
			Banks:       catMap[c.ID],
		})
	}

	var results []dto.SubjectVO
	for _, sub := range subjects {
		results = append(results, dto.SubjectVO{
			ID:          sub.ID,
			Name:        sub.Name,
			Description: sub.Description,
			Categories:  subMap[sub.ID],
		})
	}

	return results, nil
}

func (s *BankService) CreateSubject(userID int64, req dto.CreateSubjectRequest) (*dto.SubjectVO, error) {
	sub := model.CourseSubject{
		OwnerUserID: userID,
		Name:        req.Name,
		Description: req.Description,
	}
	if err := repository.DB.Create(&sub).Error; err != nil {
		return nil, err
	}
	return &dto.SubjectVO{
		ID:          sub.ID,
		Name:        sub.Name,
		Description: sub.Description,
		Categories:  []dto.CategoryVO{},
	}, nil
}

func (s *BankService) CreateCategory(userID int64, req dto.CreateCategoryRequest) (*dto.CategoryVO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("章节名称不能为空")
	}

	var subject model.CourseSubject
	if err := repository.DB.Where("id = ? AND owner_user_id = ?", req.SubjectID, userID).First(&subject).Error; err != nil {
		return nil, errors.New("科目不存在或无权限")
	}

	cat := model.CourseCategory{
		OwnerUserID: userID,
		SubjectID:   subject.ID,
		Name:        name,
		Description: strings.TrimSpace(req.Description),
	}
	if err := repository.DB.Create(&cat).Error; err != nil {
		return nil, err
	}
	return toCategoryVO(cat, nil), nil
}

func (s *BankService) UpdateCategory(userID int64, categoryID int64, req dto.UpdateCategoryRequest) (*dto.CategoryVO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("章节名称不能为空")
	}

	var result *dto.CategoryVO
	err := repository.DB.Transaction(func(tx *gorm.DB) error {
		var cat model.CourseCategory
		if err := tx.Where("id = ? AND owner_user_id = ?", categoryID, userID).First(&cat).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("章节不存在或无权限")
			}
			return err
		}

		oldName := cat.Name
		cat.Name = name
		cat.Description = strings.TrimSpace(req.Description)
		if err := tx.Save(&cat).Error; err != nil {
			return err
		}

		var bankIDs []int64
		if err := tx.Model(&model.QuestionBank{}).
			Where("owner_user_id = ? AND category_id = ?", userID, categoryID).
			Pluck("id", &bankIDs).Error; err != nil {
			return err
		}
		if len(bankIDs) > 0 && strings.TrimSpace(oldName) != "" && oldName != name {
			if err := tx.Model(&model.QuestionItem{}).
				Where("bank_id IN ? AND question_chapter = ?", bankIDs, oldName).
				Update("question_chapter", name).Error; err != nil {
				return err
			}
		}

		result = toCategoryVO(cat, nil)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *BankService) DeleteCategory(userID int64, categoryID int64) error {
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		var cat model.CourseCategory
		if err := tx.Where("id = ? AND owner_user_id = ?", categoryID, userID).First(&cat).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("章节不存在或无权限")
			}
			return err
		}

		if err := tx.Where("category_id = ? AND owner_user_id = ?", categoryID, userID).
			Delete(&model.QuestionBank{}).Error; err != nil {
			return err
		}

		return tx.Delete(&cat).Error
	})
}

func (s *BankService) CreateBank(userID int64, req dto.CreateBankRequest) (*dto.BankVO, error) {
	bank := model.QuestionBank{
		OwnerUserID: userID,
		Name:        req.Name,
		SubjectID:   req.SubjectID,
		CategoryID:  req.CategoryID,
		Description: req.Description,
		CoverURL:    req.CoverURL,
		Status:      model.BankStatusDraft,
	}

	if err := repository.DB.Create(&bank).Error; err != nil {
		return nil, err
	}

	for _, tag := range req.Tags {
		repository.DB.Create(&model.QuestionBankTag{
			BankID:  bank.ID,
			TagName: tag,
		})
	}

	return &dto.BankVO{
		ID:          bank.ID,
		Name:        bank.Name,
		SubjectID:   bank.SubjectID,
		CategoryID:  bank.CategoryID,
		Description: bank.Description,
		CoverURL:    bank.CoverURL,
		Tags:        req.Tags,
	}, nil
}

func (s *BankService) UpdateBank(userID int64, bankID int64, req dto.UpdateBankRequest) (*dto.BankVO, error) {
	bank, err := s.ensureBankAccess(userID, bankID)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errors.New("题库名称不能为空")
	}

	subjectID := bank.SubjectID
	categoryID := bank.CategoryID
	if req.SubjectID != 0 {
		subjectID = req.SubjectID
	}
	if req.CategoryID != 0 {
		categoryID = req.CategoryID
	}

	if categoryID != 0 {
		var category model.CourseCategory
		if err := repository.DB.Where("id = ? AND owner_user_id = ?", categoryID, userID).First(&category).Error; err != nil {
			return nil, errors.New("章节不存在或无权限")
		}
		if subjectID == 0 {
			subjectID = category.SubjectID
		}
		if category.SubjectID != subjectID {
			return nil, errors.New("章节不属于当前科目")
		}
	}
	if subjectID != 0 {
		var subject model.CourseSubject
		if err := repository.DB.Where("id = ? AND owner_user_id = ?", subjectID, userID).First(&subject).Error; err != nil {
			return nil, errors.New("科目不存在或无权限")
		}
	}

	tags := cleanTagList(req.Tags)
	err = repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.QuestionBank{}).
			Where("id = ? AND owner_user_id = ?", bankID, userID).
			Updates(map[string]interface{}{
				"name":        name,
				"subject_id":  subjectID,
				"category_id": categoryID,
				"description": strings.TrimSpace(req.Description),
				"cover_url":   strings.TrimSpace(req.CoverURL),
			}).Error; err != nil {
			return err
		}

		if err := tx.Where("bank_id = ?", bankID).Delete(&model.QuestionBankTag{}).Error; err != nil {
			return err
		}
		for _, tag := range tags {
			if err := tx.Create(&model.QuestionBankTag{
				BankID:  bankID,
				TagName: tag,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	if err := repository.DB.Where("id = ? AND owner_user_id = ?", bankID, userID).First(bank).Error; err != nil {
		return nil, err
	}

	return &dto.BankVO{
		ID:           bank.ID,
		Name:         bank.Name,
		SubjectID:    bank.SubjectID,
		CategoryID:   bank.CategoryID,
		Description:  bank.Description,
		CoverURL:     bank.CoverURL,
		Progress:     bank.Progress,
		StudiedCount: bank.StudiedCount,
		TotalCount:   bank.TotalCount,
		Favorite:     bank.Favorite,
		NeedReview:   bank.NeedReview,
		Tags:         tags,
		UpdatedAt:    bank.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *BankService) GetBankDetail(userID int64, bankID int64) (*dto.BankDetailVO, error) {
	var bank model.QuestionBank
	if err := repository.DB.Where("id = ? AND owner_user_id = ?", bankID, userID).First(&bank).Error; err != nil {
		return nil, errors.New("题库不存在或无权限")
	}

	chapterName := s.resolveBankChapterName(userID, &bank)

	var tags []model.QuestionBankTag
	repository.DB.Where("bank_id = ?", bankID).Find(&tags)
	var tagStrings []string
	for _, t := range tags {
		tagStrings = append(tagStrings, t.TagName)
	}

	var items []model.QuestionItem
	repository.DB.Where("bank_id = ?", bankID).Order("id asc").Find(&items)
	questionIDs := make([]int64, 0, len(items))
	for _, item := range items {
		questionIDs = append(questionIDs, item.ID)
	}
	noteMap := s.listQuestionNoteMap(userID, bankID, questionIDs)

	qVOs := make([]dto.BankQuestionVO, 0, len(items))
	for _, item := range items {
		qVO := toBankQuestionVO(item, chapterName)
		qVO.Note = noteMap[item.ID]
		qVOs = append(qVOs, qVO)
	}

	return &dto.BankDetailVO{
		BankVO: dto.BankVO{
			ID:           bank.ID,
			Name:         bank.Name,
			SubjectID:    bank.SubjectID,
			CategoryID:   bank.CategoryID,
			CategoryName: chapterName,
			Description:  bank.Description,
			CoverURL:     bank.CoverURL,
			Progress:     bank.Progress,
			StudiedCount: bank.StudiedCount,
			TotalCount:   bank.TotalCount,
			Favorite:     bank.Favorite,
			NeedReview:   bank.NeedReview,
			Tags:         tagStrings,
			UpdatedAt:    bank.UpdatedAt.Format("2006-01-02 15:04:05"),
		},
		Questions: qVOs,
	}, nil
}

func (s *BankService) ListQuestions(
	userID int64,
	bankID int64,
	page int,
	size int,
	keyword string,
	questionType string,
	status string,
	sort string,
) (*dto.QuestionPageVO, error) {
	bank, err := s.ensureBankAccess(userID, bankID)
	if err != nil {
		return nil, err
	}

	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}
	if size > 100 {
		size = 100
	}

	query := repository.DB.Model(&model.QuestionItem{}).Where("bank_id = ?", bankID)

	if keyword = strings.TrimSpace(keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where(
			"question_title LIKE ? OR correct_answer LIKE ? OR question_analysis LIKE ?",
			like,
			like,
			like,
		)
	}

	if rawType := strings.ToLower(strings.TrimSpace(questionType)); rawType != "" && rawType != "all" {
		query = query.Where("question_type = ?", normalizeQuestionType(rawType))
	}

	switch strings.ToLower(strings.TrimSpace(status)) {
	case "unanswered":
		query = query.Where("correct_flag IS NULL")
	case "correct":
		query = query.Where("correct_flag = ?", true)
	case "wrong":
		query = query.Where("correct_flag = ?", false)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	order := "id desc"
	switch strings.ToLower(strings.TrimSpace(sort)) {
	case "id_asc":
		order = "id asc"
	case "wrong_first":
		order = "CASE WHEN correct_flag = 0 THEN 0 WHEN correct_flag = 1 THEN 1 ELSE 2 END asc, id asc"
	case "unanswered_first":
		order = "CASE WHEN correct_flag IS NULL THEN 0 WHEN correct_flag = 0 THEN 1 ELSE 2 END asc, id asc"
	}

	var items []model.QuestionItem
	if err := query.
		Order(order).
		Offset((page - 1) * size).
		Limit(size).
		Find(&items).Error; err != nil {
		return nil, err
	}

	chapterName := s.resolveBankChapterName(userID, bank)
	records := make([]dto.BankQuestionVO, 0, len(items))
	for _, item := range items {
		records = append(records, toBankQuestionVO(item, chapterName))
	}

	return &dto.QuestionPageVO{
		Records: records,
		Current: page,
		Size:    size,
		Total:   total,
	}, nil
}

func (s *BankService) GetPracticeOverview(userID int64, bankID int64) (*dto.PracticeOverviewVO, error) {
	// 简单实现
	return &dto.PracticeOverviewVO{}, nil
}

func (s *BankService) ResetPractice(userID int64, bankID int64) error {
	repository.DB.Model(&model.QuestionItem{}).Where("bank_id = ?", bankID).Updates(map[string]interface{}{
		"completed":    false,
		"correct_flag": nil,
	})
	return nil
}

func (s *BankService) CreateQuestion(userID int64, bankID int64, req dto.CreateQuestionRequest) (*dto.BankQuestionVO, error) {
	bank, err := s.ensureBankAccess(userID, bankID)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errors.New("题干不能为空")
	}

	questionType := normalizeQuestionType(req.Type)
	options := cleanOptionList(req.Options)
	subQuestions := []dto.OpenSubQuestionVO{}
	if questionType == "blank" || questionType == "open" {
		options = []string{}
		if questionType == "open" {
			subQuestions = cleanOpenSubQuestions(req.SubQuestions)
		}
	} else if len(options) < 2 {
		return nil, errors.New("选择题或判断题至少需要 2 个选项")
	}

	optionsJSON, err := json.Marshal(options)
	if err != nil {
		return nil, err
	}
	subQuestionsJSON, err := marshalOpenSubQuestions(subQuestions)
	if err != nil {
		return nil, err
	}

	chapterName := s.resolveBankChapterName(userID, bank)
	item := model.QuestionItem{
		BankID:              bankID,
		QuestionTitle:       title,
		QuestionType:        questionType,
		QuestionChapter:     chapterName,
		QuestionOptionsJSON: string(optionsJSON),
		SubQuestionsJSON:    subQuestionsJSON,
		QuestionAnalysis:    strings.TrimSpace(req.Analysis),
		CorrectAnswer:       strings.TrimSpace(req.Answer),
	}

	if err := repository.DB.Create(&item).Error; err != nil {
		return nil, err
	}
	repository.DB.Model(&model.QuestionBank{}).Where("id = ?", bankID).UpdateColumn("total_count", gorm.Expr("total_count + ?", 1))

	return &dto.BankQuestionVO{
		ID:           item.ID,
		Title:        item.QuestionTitle,
		Type:         item.QuestionType,
		Chapter:      chapterName,
		Options:      options,
		SubQuestions: subQuestions,
		Analysis:     item.QuestionAnalysis,
		Answer:       item.CorrectAnswer,
	}, nil
}

func (s *BankService) UpdateQuestion(userID int64, bankID int64, questionID int64, req dto.UpdateQuestionRequest) (*dto.BankQuestionVO, error) {
	bank, err := s.ensureBankAccess(userID, bankID)
	if err != nil {
		return nil, err
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errors.New("题干不能为空")
	}

	var item model.QuestionItem
	if err := repository.DB.Where("id = ? AND bank_id = ?", questionID, bankID).First(&item).Error; err != nil {
		return nil, errors.New("题目不存在")
	}

	questionType := normalizeQuestionType(req.Type)
	options := cleanOptionList(req.Options)
	subQuestions := []dto.OpenSubQuestionVO{}
	if questionType == "blank" || questionType == "open" {
		options = []string{}
		if questionType == "open" {
			subQuestions = cleanOpenSubQuestions(req.SubQuestions)
		}
	} else if len(options) < 2 {
		return nil, errors.New("选择题或判断题至少需要 2 个选项")
	}

	optionsJSON, err := json.Marshal(options)
	if err != nil {
		return nil, err
	}
	subQuestionsJSON, err := marshalOpenSubQuestions(subQuestions)
	if err != nil {
		return nil, err
	}

	item.QuestionTitle = title
	item.QuestionType = questionType
	chapterName := s.resolveBankChapterName(userID, bank)
	item.QuestionChapter = chapterName
	item.QuestionOptionsJSON = string(optionsJSON)
	item.SubQuestionsJSON = subQuestionsJSON
	item.QuestionAnalysis = strings.TrimSpace(req.Analysis)
	item.CorrectAnswer = strings.TrimSpace(req.Answer)
	item.AIExplanation = ""

	if err := repository.DB.Save(&item).Error; err != nil {
		return nil, err
	}

	return &dto.BankQuestionVO{
		ID:            item.ID,
		Title:         item.QuestionTitle,
		Type:          item.QuestionType,
		Chapter:       chapterName,
		Options:       options,
		SubQuestions:  subQuestions,
		Analysis:      item.QuestionAnalysis,
		AIExplanation: item.AIExplanation,
		Answer:        item.CorrectAnswer,
		Completed:     item.Completed,
		Correct:       item.CorrectFlag,
	}, nil
}

func (s *BankService) DeleteQuestion(userID int64, bankID int64, questionID int64) error {
	if _, err := s.ensureBankAccess(userID, bankID); err != nil {
		return err
	}

	var item model.QuestionItem
	if err := repository.DB.Where("id = ? AND bank_id = ?", questionID, bankID).First(&item).Error; err != nil {
		return errors.New("题目不存在")
	}

	return repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&item).Error; err != nil {
			return err
		}

		updates := map[string]interface{}{
			"total_count": gorm.Expr("CASE WHEN total_count > 0 THEN total_count - 1 ELSE 0 END"),
		}
		if item.Completed {
			updates["studied_count"] = gorm.Expr("CASE WHEN studied_count > 0 THEN studied_count - 1 ELSE 0 END")
		}

		return tx.Model(&model.QuestionBank{}).
			Where("id = ? AND owner_user_id = ?", bankID, userID).
			Updates(updates).Error
	})
}

func (s *BankService) ImportQuestions(userID int64, bankID int64, file *multipart.FileHeader) (*dto.QuestionImportResultVO, error) {
	bank, err := s.ensureBankAccess(userID, bankID)
	if err != nil {
		return nil, err
	}

	questions, err := parseQuestionImportFile(file)
	if err != nil {
		return nil, err
	}

	return s.importQuestionDrafts(userID, bankID, bank, questions)
}

func (s *BankService) ExportPaperPDF(userID int64, bankID int64, req dto.ExportPaperPDFRequest) ([]byte, string, error) {
	bank, err := s.ensureBankAccess(userID, bankID)
	if err != nil {
		return nil, "", err
	}
	if len(req.QuestionIDs) == 0 {
		return nil, "", errors.New("请选择要导出的题目")
	}

	orderedIDs := dedupeInt64(req.QuestionIDs)
	var items []model.QuestionItem
	if err := repository.DB.Where("bank_id = ? AND id IN ?", bankID, orderedIDs).Find(&items).Error; err != nil {
		return nil, "", err
	}
	if len(items) == 0 {
		return nil, "", errors.New("没有可导出的题目")
	}

	itemMap := make(map[int64]model.QuestionItem, len(items))
	for _, item := range items {
		itemMap[item.ID] = item
	}

	chapterName := s.resolveBankChapterName(userID, bank)
	questions := make([]dto.BankQuestionVO, 0, len(orderedIDs))
	for _, id := range orderedIDs {
		item, ok := itemMap[id]
		if !ok {
			continue
		}
		questions = append(questions, toBankQuestionVO(item, chapterName))
	}
	if len(questions) == 0 {
		return nil, "", errors.New("没有可导出的题目")
	}

	data, err := buildPaperPDF(bank.Name, chapterName, questions, req.IncludeAnswerSheet)
	if err != nil {
		return nil, "", err
	}

	filename := sanitizeASCIIFilename(bank.Name)
	if filename == "" {
		filename = "paper"
	}
	return data, filename + ".pdf", nil
}

func (s *BankService) ParseQuestionsWithAI(
	ctx context.Context,
	userID int64,
	bankID int64,
	questionFiles []*multipart.FileHeader,
	answerFiles []*multipart.FileHeader,
) (*dto.AIQuestionParseResultVO, error) {
	if _, err := s.ensureBankAccess(userID, bankID); err != nil {
		return nil, err
	}
	if len(questionFiles) == 0 {
		return nil, errors.New("请至少上传一个题目文件或图片")
	}

	questionParts, questionWarnings, err := readAIImportFiles(questionFiles, "question")
	if err != nil {
		return nil, err
	}
	answerParts, answerWarnings, err := readAIImportFiles(answerFiles, "answer")
	if err != nil {
		return nil, err
	}

	if len(questionParts) == 0 {
		return nil, errors.New("题目上传中没有可解析的文本或图片，请上传清晰图片或 txt/md 文本")
	}

	warnings := append(questionWarnings, answerWarnings...)
	return DefaultAiService.ParseQuestionImport(ctx, questionParts, answerParts, warnings)
}

func (s *BankService) ConfirmAIQuestionImport(
	userID int64,
	bankID int64,
	req dto.ConfirmAIQuestionImportRequest,
) (*dto.QuestionImportResultVO, error) {
	bank, err := s.ensureBankAccess(userID, bankID)
	if err != nil {
		return nil, err
	}
	if len(req.Questions) == 0 {
		return nil, errors.New("没有可导入题目")
	}

	result := &dto.QuestionImportResultVO{
		DetectedCount: len(req.Questions),
	}

	importResult, err := s.importQuestionDrafts(userID, bankID, bank, req.Questions)
	if err != nil {
		return nil, err
	}
	result.ImportedCount = importResult.ImportedCount
	result.FailedCount = importResult.FailedCount
	result.FailureReasons = importResult.FailureReasons
	return result, nil
}

func (s *BankService) SubmitQuestion(
	ctx context.Context,
	userID int64,
	bankID int64,
	questionID int64,
	req dto.SubmitQuestionRequest,
) (*dto.SubmitQuestionResultVO, error) {
	if _, err := s.ensureBankAccess(userID, bankID); err != nil {
		return nil, err
	}

	var item model.QuestionItem
	if err := repository.DB.Where("id = ? AND bank_id = ?", questionID, bankID).First(&item).Error; err != nil {
		return nil, errors.New("题目不存在")
	}

	userAnswer := strings.TrimSpace(req.UserAnswer)
	if userAnswer == "" {
		userAnswer = strings.TrimSpace(req.SelectedOption)
	}
	if userAnswer == "" {
		return nil, errors.New("请先填写答案")
	}

	var aiScore *int
	aiFeedback := ""
	correct := false
	correctAnswer := item.CorrectAnswer
	analysis := item.QuestionAnalysis
	if normalizeQuestionType(item.QuestionType) == "open" {
		subQuestions := parseOpenSubQuestionsFromDB(item.SubQuestionsJSON)
		correctAnswer = composeOpenReferenceAnswer(item.CorrectAnswer, subQuestions)
		analysis = composeOpenAnalysis(item.QuestionAnalysis, subQuestions)
		score, judgedCorrect, feedback, err := DefaultAiService.GradeOpenQuestion(
			ctx,
			composeOpenQuestionMarkdown(item.QuestionTitle, subQuestions),
			correctAnswer,
			analysis,
			userAnswer,
		)
		if err != nil {
			return nil, fmt.Errorf("AI 判分失败: %w", err)
		}
		aiScore = &score
		aiFeedback = feedback
		correct = judgedCorrect
	} else {
		correct = compareAnswer(item.CorrectAnswer, userAnswer, item.QuestionType)
	}
	item.Completed = true
	item.CorrectFlag = &correct

	if err := repository.DB.Save(&item).Error; err != nil {
		return nil, err
	}

	return &dto.SubmitQuestionResultVO{
		QuestionID:     item.ID,
		Completed:      item.Completed,
		Correct:        correct,
		SelectedOption: userAnswer,
		CorrectAnswer:  correctAnswer,
		Analysis:       analysis,
		AIScore:        aiScore,
		AIFeedback:     aiFeedback,
	}, nil
}

func (s *BankService) GenerateQuestionAIExplanation(
	ctx context.Context,
	userID int64,
	bankID int64,
	questionID int64,
) (*dto.QuestionAIExplanationVO, error) {
	if _, err := s.ensureBankAccess(userID, bankID); err != nil {
		return nil, err
	}

	var item model.QuestionItem
	if err := repository.DB.Where("id = ? AND bank_id = ?", questionID, bankID).First(&item).Error; err != nil {
		return nil, errors.New("题目不存在")
	}

	if cached := strings.TrimSpace(item.AIExplanation); cached != "" {
		return &dto.QuestionAIExplanationVO{
			QuestionID: item.ID,
			Content:    cached,
			Cached:     true,
		}, nil
	}

	content, err := DefaultAiService.GenerateQuestionExplanation(ctx, aiExplanationPrompt(item))
	if err != nil {
		return nil, err
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return nil, errors.New("AI 未返回解析内容")
	}

	if err := repository.DB.Model(&model.QuestionItem{}).
		Where("id = ? AND bank_id = ?", questionID, bankID).
		Update("ai_explanation", content).Error; err != nil {
		return nil, err
	}

	return &dto.QuestionAIExplanationVO{
		QuestionID: item.ID,
		Content:    content,
		Cached:     false,
	}, nil
}

func (s *BankService) GetQuestionNote(userID int64, bankID int64, questionID int64) (*dto.QuestionNoteVO, error) {
	if _, err := s.ensureBankAccess(userID, bankID); err != nil {
		return nil, err
	}

	item, err := s.getBankQuestion(bankID, questionID)
	if err != nil {
		return nil, err
	}

	var note model.QuestionNote
	if err := repository.DB.Where("user_id = ? AND bank_id = ? AND question_id = ?", userID, bankID, questionID).
		First(&note).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &dto.QuestionNoteVO{
				BankID:        bankID,
				QuestionID:    questionID,
				QuestionTitle: item.QuestionTitle,
				QuestionType:  item.QuestionType,
				Chapter:       item.QuestionChapter,
			}, nil
		}
		return nil, err
	}
	return toQuestionNoteVO(note, item), nil
}

func (s *BankService) SaveQuestionNote(userID int64, bankID int64, questionID int64, req dto.SaveQuestionNoteRequest) (*dto.QuestionNoteVO, error) {
	if _, err := s.ensureBankAccess(userID, bankID); err != nil {
		return nil, err
	}

	item, err := s.getBankQuestion(bankID, questionID)
	if err != nil {
		return nil, err
	}

	content := strings.TrimSpace(req.Content)
	if content == "" {
		if err := repository.DB.Unscoped().
			Where("user_id = ? AND bank_id = ? AND question_id = ?", userID, bankID, questionID).
			Delete(&model.QuestionNote{}).Error; err != nil {
			return nil, err
		}
		return &dto.QuestionNoteVO{
			BankID:        bankID,
			QuestionID:    questionID,
			QuestionTitle: item.QuestionTitle,
			QuestionType:  item.QuestionType,
			Chapter:       item.QuestionChapter,
		}, nil
	}

	var note model.QuestionNote
	err = repository.DB.Where("user_id = ? AND bank_id = ? AND question_id = ?", userID, bankID, questionID).First(&note).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		note = model.QuestionNote{
			UserID:     userID,
			BankID:     bankID,
			QuestionID: questionID,
			Content:    content,
		}
		if err := repository.DB.Create(&note).Error; err != nil {
			return nil, err
		}
		return toQuestionNoteVO(note, item), nil
	}

	note.Content = content
	if err := repository.DB.Save(&note).Error; err != nil {
		return nil, err
	}
	return toQuestionNoteVO(note, item), nil
}

func (s *BankService) ListQuestionNotes(userID int64, bankID int64) ([]dto.QuestionNoteVO, error) {
	if _, err := s.ensureBankAccess(userID, bankID); err != nil {
		return nil, err
	}

	var notes []model.QuestionNote
	if err := repository.DB.Where("user_id = ? AND bank_id = ?", userID, bankID).
		Order("updated_at desc").
		Find(&notes).Error; err != nil {
		return nil, err
	}
	if len(notes) == 0 {
		return []dto.QuestionNoteVO{}, nil
	}

	questionIDs := make([]int64, 0, len(notes))
	for _, note := range notes {
		questionIDs = append(questionIDs, note.QuestionID)
	}

	itemMap := s.listQuestionItemMap(bankID, questionIDs)
	result := make([]dto.QuestionNoteVO, 0, len(notes))
	for _, note := range notes {
		item, ok := itemMap[note.QuestionID]
		if !ok {
			continue
		}
		result = append(result, *toQuestionNoteVO(note, item))
	}
	return result, nil
}

func (s *BankService) importQuestionDrafts(
	userID int64,
	bankID int64,
	bank *model.QuestionBank,
	questions []dto.AIQuestionDraftVO,
) (*dto.QuestionImportResultVO, error) {
	result := &dto.QuestionImportResultVO{
		DetectedCount: len(questions),
	}
	chapterName := s.resolveBankChapterName(userID, bank)

	err := repository.DB.Transaction(func(tx *gorm.DB) error {
		for index, question := range questions {
			title := strings.TrimSpace(question.Title)
			if title == "" {
				result.FailedCount++
				result.FailureReasons = append(result.FailureReasons, fmt.Sprintf("第 %d 题缺少题干", index+1))
				continue
			}

			questionType := normalizeQuestionType(question.Type)
			options := cleanOptionList(question.Options)
			subQuestions := []dto.OpenSubQuestionVO{}
			if questionType == "judge" && len(options) == 0 {
				options = []string{"正确", "错误"}
			}
			if questionType == "blank" || questionType == "open" {
				options = []string{}
				if questionType == "open" {
					subQuestions = cleanOpenSubQuestions(question.SubQuestions)
				}
			}
			if questionType != "blank" && questionType != "open" && len(options) < 2 {
				result.FailedCount++
				result.FailureReasons = append(result.FailureReasons, fmt.Sprintf("第 %d 题选择项不足", index+1))
				continue
			}

			optionsJSON, err := json.Marshal(options)
			if err != nil {
				result.FailedCount++
				result.FailureReasons = append(result.FailureReasons, fmt.Sprintf("第 %d 题选项序列化失败", index+1))
				continue
			}
			subQuestionsJSON, err := marshalOpenSubQuestions(subQuestions)
			if err != nil {
				result.FailedCount++
				result.FailureReasons = append(result.FailureReasons, fmt.Sprintf("第 %d 题小问序列化失败", index+1))
				continue
			}

			item := model.QuestionItem{
				BankID:              bankID,
				QuestionTitle:       title,
				QuestionType:        questionType,
				QuestionChapter:     chapterName,
				QuestionOptionsJSON: string(optionsJSON),
				SubQuestionsJSON:    subQuestionsJSON,
				QuestionAnalysis:    strings.TrimSpace(question.Analysis),
				CorrectAnswer:       strings.TrimSpace(question.Answer),
				SortNo:              index + 1,
			}
			if err := tx.Create(&item).Error; err != nil {
				result.FailedCount++
				result.FailureReasons = append(result.FailureReasons, fmt.Sprintf("第 %d 题导入失败: %s", index+1, err.Error()))
				continue
			}
			result.ImportedCount++
		}

		if result.ImportedCount > 0 {
			if err := tx.Model(&model.QuestionBank{}).
				Where("id = ? AND owner_user_id = ?", bankID, userID).
				UpdateColumn("total_count", gorm.Expr("total_count + ?", result.ImportedCount)).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *BankService) DeleteBank(userID int64, bankID int64) error {
	return repository.DB.Where("id = ? AND owner_user_id = ?", bankID, userID).Delete(&model.QuestionBank{}).Error
}

func (s *BankService) ToggleFavorite(userID int64, bankID int64) (bool, error) {
	var bank model.QuestionBank
	if err := repository.DB.Where("id = ? AND owner_user_id = ?", bankID, userID).First(&bank).Error; err != nil {
		return false, errors.New("题库不存在或无权限")
	}
	newVal := !bank.Favorite
	if err := repository.DB.Model(&bank).Update("favorite", newVal).Error; err != nil {
		return false, err
	}
	return newVal, nil
}

func compareAnswer(correctAnswer string, userAnswer string, questionType string) bool {
	correct := strings.TrimSpace(correctAnswer)
	answer := strings.TrimSpace(userAnswer)
	if normalizeQuestionType(questionType) == "multi" {
		return normalizeChoiceAnswer(correct) == normalizeChoiceAnswer(answer)
	}
	return strings.EqualFold(correct, answer)
}

func toBankQuestionVO(item model.QuestionItem, chapterName string) dto.BankQuestionVO {
	return dto.BankQuestionVO{
		ID:            item.ID,
		Title:         item.QuestionTitle,
		Type:          item.QuestionType,
		Chapter:       firstNonEmpty(chapterName, item.QuestionChapter),
		Options:       parseOptionsFromDB(item.QuestionOptionsJSON),
		Analysis:      item.QuestionAnalysis,
		AIExplanation: item.AIExplanation,
		Answer:        item.CorrectAnswer,
		SubQuestions:  parseOpenSubQuestionsFromDB(item.SubQuestionsJSON),
		Completed:     item.Completed,
		Correct:       item.CorrectFlag,
	}
}

func toCategoryVO(cat model.CourseCategory, banks []dto.BankVO) *dto.CategoryVO {
	if banks == nil {
		banks = []dto.BankVO{}
	}
	return &dto.CategoryVO{
		ID:          cat.ID,
		SubjectID:   cat.SubjectID,
		Name:        cat.Name,
		Description: cat.Description,
		Banks:       banks,
	}
}

func (s *BankService) getBankQuestion(bankID int64, questionID int64) (model.QuestionItem, error) {
	var item model.QuestionItem
	if err := repository.DB.Where("id = ? AND bank_id = ?", questionID, bankID).First(&item).Error; err != nil {
		return model.QuestionItem{}, errors.New("题目不存在")
	}
	return item, nil
}

func (s *BankService) listQuestionNoteMap(userID int64, bankID int64, questionIDs []int64) map[int64]*dto.QuestionNoteVO {
	result := make(map[int64]*dto.QuestionNoteVO)
	if len(questionIDs) == 0 {
		return result
	}

	var notes []model.QuestionNote
	if err := repository.DB.Where("user_id = ? AND bank_id = ? AND question_id IN ?", userID, bankID, questionIDs).
		Find(&notes).Error; err != nil {
		return result
	}
	if len(notes) == 0 {
		return result
	}

	itemMap := s.listQuestionItemMap(bankID, questionIDs)
	for _, note := range notes {
		item, ok := itemMap[note.QuestionID]
		if !ok {
			continue
		}
		result[note.QuestionID] = toQuestionNoteVO(note, item)
	}
	return result
}

func (s *BankService) listQuestionItemMap(bankID int64, questionIDs []int64) map[int64]model.QuestionItem {
	result := make(map[int64]model.QuestionItem)
	if len(questionIDs) == 0 {
		return result
	}

	var items []model.QuestionItem
	if err := repository.DB.Where("bank_id = ? AND id IN ?", bankID, questionIDs).Find(&items).Error; err != nil {
		return result
	}
	for _, item := range items {
		result[item.ID] = item
	}
	return result
}

func toQuestionNoteVO(note model.QuestionNote, item model.QuestionItem) *dto.QuestionNoteVO {
	return &dto.QuestionNoteVO{
		ID:            note.ID,
		BankID:        note.BankID,
		QuestionID:    note.QuestionID,
		QuestionTitle: item.QuestionTitle,
		QuestionType:  item.QuestionType,
		Chapter:       item.QuestionChapter,
		Content:       note.Content,
		UpdatedAt:     note.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func cleanOpenSubQuestions(items []dto.OpenSubQuestionVO) []dto.OpenSubQuestionVO {
	result := make([]dto.OpenSubQuestionVO, 0, len(items))
	for index, item := range items {
		title := strings.TrimSpace(item.Title)
		answer := strings.TrimSpace(item.Answer)
		analysis := strings.TrimSpace(item.Analysis)
		if title == "" && answer == "" && analysis == "" {
			continue
		}
		id := strings.TrimSpace(item.ID)
		if id == "" {
			id = fmt.Sprintf("sub-%d", index+1)
		}
		result = append(result, dto.OpenSubQuestionVO{
			ID:       id,
			Title:    title,
			Answer:   answer,
			Analysis: analysis,
		})
	}
	return result
}

func marshalOpenSubQuestions(items []dto.OpenSubQuestionVO) (string, error) {
	if len(items) == 0 {
		return "", nil
	}
	data, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func parseOpenSubQuestionsFromDB(raw string) []dto.OpenSubQuestionVO {
	value := strings.TrimSpace(raw)
	if value == "" {
		return []dto.OpenSubQuestionVO{}
	}
	var items []dto.OpenSubQuestionVO
	if err := json.Unmarshal([]byte(value), &items); err != nil {
		return []dto.OpenSubQuestionVO{}
	}
	return cleanOpenSubQuestions(items)
}

func composeOpenQuestionMarkdown(title string, subQuestions []dto.OpenSubQuestionVO) string {
	parts := []string{strings.TrimSpace(title)}
	for index, item := range subQuestions {
		if strings.TrimSpace(item.Title) == "" {
			continue
		}
		parts = append(parts, fmt.Sprintf("### 小问 %d\n%s", index+1, strings.TrimSpace(item.Title)))
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

func composeOpenReferenceAnswer(answer string, subQuestions []dto.OpenSubQuestionVO) string {
	parts := make([]string, 0, len(subQuestions)+1)
	if value := strings.TrimSpace(answer); value != "" {
		parts = append(parts, value)
	}
	for index, item := range subQuestions {
		if strings.TrimSpace(item.Answer) == "" {
			continue
		}
		parts = append(parts, fmt.Sprintf("小问 %d 参考答案：%s", index+1, strings.TrimSpace(item.Answer)))
	}
	return strings.Join(parts, "\n\n")
}

func composeOpenAnalysis(analysis string, subQuestions []dto.OpenSubQuestionVO) string {
	parts := make([]string, 0, len(subQuestions)+1)
	if value := strings.TrimSpace(analysis); value != "" {
		parts = append(parts, value)
	}
	for index, item := range subQuestions {
		if strings.TrimSpace(item.Analysis) == "" {
			continue
		}
		parts = append(parts, fmt.Sprintf("小问 %d 解析：%s", index+1, strings.TrimSpace(item.Analysis)))
	}
	return strings.Join(parts, "\n\n")
}

func aiExplanationPrompt(item model.QuestionItem) string {
	questionType := normalizeQuestionType(item.QuestionType)
	options := parseOptionsFromDB(item.QuestionOptionsJSON)
	subQuestions := parseOpenSubQuestionsFromDB(item.SubQuestionsJSON)

	lines := []string{
		"请对下面这道题进行简明解析，帮助考生快速复盘。",
		"题型：" + questionTypeLabel(questionType),
		"章节：" + firstNonEmpty(strings.TrimSpace(item.QuestionChapter), "未分章"),
		"题目：" + strings.TrimSpace(item.QuestionTitle),
	}
	for index, option := range options {
		lines = append(lines, fmt.Sprintf("%s. %s", string(rune('A'+index)), option))
	}
	if strings.TrimSpace(item.CorrectAnswer) != "" {
		lines = append(lines, "正确答案："+strings.TrimSpace(item.CorrectAnswer))
	}
	if strings.TrimSpace(item.QuestionAnalysis) != "" {
		lines = append(lines, "已有解析："+strings.TrimSpace(item.QuestionAnalysis))
	}
	for index, sub := range subQuestions {
		lines = append(lines, fmt.Sprintf("小问 %d：%s", index+1, strings.TrimSpace(sub.Title)))
		if strings.TrimSpace(sub.Answer) != "" {
			lines = append(lines, fmt.Sprintf("小问 %d 参考答案：%s", index+1, strings.TrimSpace(sub.Answer)))
		}
		if strings.TrimSpace(sub.Analysis) != "" {
			lines = append(lines, fmt.Sprintf("小问 %d 已有解析：%s", index+1, strings.TrimSpace(sub.Analysis)))
		}
	}
	lines = append(lines, "请按“结论-推理步骤-易错点”输出，保持简明，不要重复题干。")
	return strings.Join(lines, "\n")
}

func normalizeChoiceAnswer(value string) string {
	parts := strings.FieldsFunc(strings.ToUpper(value), func(r rune) bool {
		return r == ',' || r == '，' || r == '、' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	return strings.Join(cleaned, ",")
}

func (s *BankService) ensureBankAccess(userID int64, bankID int64) (*model.QuestionBank, error) {
	var bank model.QuestionBank
	if err := repository.DB.Where("id = ? AND owner_user_id = ?", bankID, userID).First(&bank).Error; err != nil {
		return nil, errors.New("题库不存在或无权限")
	}
	return &bank, nil
}

func (s *BankService) resolveBankChapterName(userID int64, bank *model.QuestionBank) string {
	if bank == nil || bank.CategoryID == 0 {
		return ""
	}

	var category model.CourseCategory
	if err := repository.DB.Where("id = ? AND owner_user_id = ?", bank.CategoryID, userID).First(&category).Error; err != nil {
		return ""
	}
	return strings.TrimSpace(category.Name)
}

func (s *BankService) listTagsByBankIDs(bankIDs []int64) map[int64][]string {
	result := make(map[int64][]string)
	if len(bankIDs) == 0 {
		return result
	}

	var tags []model.QuestionBankTag
	repository.DB.Where("bank_id IN ?", bankIDs).Find(&tags)
	for _, tag := range tags {
		result[tag.BankID] = append(result[tag.BankID], tag.TagName)
	}
	return result
}

func cleanTagList(tags []string) []string {
	cleaned := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		normalized := strings.TrimSpace(tag)
		if normalized == "" {
			continue
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		cleaned = append(cleaned, normalized)
	}
	return cleaned
}

func readAIImportFiles(headers []*multipart.FileHeader, kind string) ([]aiImportFilePart, []string, error) {
	parts := make([]aiImportFilePart, 0, len(headers))
	warnings := make([]string, 0)

	for _, header := range headers {
		file, err := header.Open()
		if err != nil {
			return nil, nil, err
		}

		data, readErr := io.ReadAll(io.LimitReader(file, maxAIImportFileSize+1))
		closeErr := file.Close()
		if readErr != nil {
			return nil, nil, readErr
		}
		if closeErr != nil {
			return nil, nil, closeErr
		}

		if int64(len(data)) > maxAIImportFileSize {
			warnings = append(warnings, fmt.Sprintf("%s 超过 8MB，已跳过", header.Filename))
			continue
		}

		contentType := resolveContentType(header, data)
		ext := strings.ToLower(filepath.Ext(header.Filename))
		if strings.HasPrefix(contentType, "image/") {
			parts = append(parts, aiImportFilePart{
				Name:    header.Filename,
				Kind:    kind,
				MIME:    contentType,
				DataURL: fmt.Sprintf("data:%s;base64,%s", contentType, base64.StdEncoding.EncodeToString(data)),
			})
			continue
		}

		if ext == ".docx" {
			text, err := extractDocxText(data)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("%s 文本抽取失败，请转换为图片或 txt/md 文本", header.Filename))
				continue
			}
			parts = append(parts, aiImportFilePart{
				Name: header.Filename,
				Kind: kind,
				MIME: contentType,
				Text: text,
			})
			continue
		}

		if isTextImportFile(contentType, ext) {
			parts = append(parts, aiImportFilePart{
				Name: header.Filename,
				Kind: kind,
				MIME: contentType,
				Text: string(data),
			})
			continue
		}

		warnings = append(warnings, fmt.Sprintf("%s 暂不支持直接解析，请转换为清晰图片或 txt/md 文本", header.Filename))
	}

	return parts, warnings, nil
}

func parseQuestionImportFile(header *multipart.FileHeader) ([]dto.AIQuestionDraftVO, error) {
	file, err := header.Open()
	if err != nil {
		return nil, err
	}

	data, readErr := io.ReadAll(io.LimitReader(file, maxAIImportFileSize+1))
	closeErr := file.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if int64(len(data)) > maxAIImportFileSize {
		return nil, errors.New("导入文件超过 8MB")
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	content := strings.TrimSpace(string(data))
	if content == "" {
		return nil, errors.New("导入文件为空")
	}

	switch ext {
	case ".json":
		return parseQuestionExportJSON(content)
	case ".md", ".markdown":
		return parseQuestionExportMarkdown(content)
	default:
		return nil, errors.New("当前普通导入仅支持从题目管理导出的 JSON 或 Markdown 文件")
	}
}

func parseQuestionExportMarkdown(content string) ([]dto.AIQuestionDraftVO, error) {
	patterns := []*regexp.Regexp{
		regexp.MustCompile("(?s)```bigo-json\\s*(.*?)\\s*```"),
		regexp.MustCompile("(?s)```json\\s*(.*?)\\s*```"),
	}
	for _, pattern := range patterns {
		match := pattern.FindStringSubmatch(content)
		if len(match) >= 2 {
			return parseQuestionExportJSON(match[1])
		}
	}
	return nil, errors.New("Markdown 文件缺少 bigo-json 导出数据块")
}

func parseQuestionExportJSON(content string) ([]dto.AIQuestionDraftVO, error) {
	var payload bigoQuestionExportPayload
	if err := json.Unmarshal([]byte(content), &payload); err == nil && len(payload.Questions) > 0 {
		if strings.TrimSpace(payload.Format) != "" && payload.Format != "bigo-question-export-v1" {
			return nil, fmt.Errorf("不支持的导入格式: %s", payload.Format)
		}
		return payload.Questions, nil
	}

	var questions []dto.AIQuestionDraftVO
	if err := json.Unmarshal([]byte(content), &questions); err != nil {
		return nil, errors.New("导入文件不是合法的题目 JSON")
	}
	if len(questions) == 0 {
		return nil, errors.New("导入文件未包含题目")
	}
	return questions, nil
}

func resolveContentType(header *multipart.FileHeader, data []byte) string {
	if contentType := strings.TrimSpace(header.Header.Get("Content-Type")); contentType != "" && contentType != "application/octet-stream" {
		return contentType
	}
	if byExt := mime.TypeByExtension(strings.ToLower(filepath.Ext(header.Filename))); byExt != "" {
		return byExt
	}
	return http.DetectContentType(data)
}

func isTextImportFile(contentType string, ext string) bool {
	if strings.HasPrefix(contentType, "text/") {
		return true
	}
	switch ext {
	case ".txt", ".md", ".csv", ".json":
		return true
	default:
		return false
	}
}

func parseOptionsFromDB(raw string) []string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return []string{}
	}

	var options []string
	if err := json.Unmarshal([]byte(value), &options); err == nil {
		return cleanOptionList(options)
	}

	lines := strings.FieldsFunc(value, func(r rune) bool {
		return r == '\n' || r == '\r' || r == ';' || r == '；'
	})
	return cleanOptionList(lines)
}

func buildPaperPDF(bankName string, chapterName string, questions []dto.BankQuestionVO, includeAnswerSheet bool) ([]byte, error) {
	fontPath, err := resolvePDFFontPath()
	if err != nil {
		return nil, err
	}

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(16, 18, 16)
	pdf.SetAutoPageBreak(true, 18)
	pdf.AddUTF8Font("cn", "", fontPath)
	pdf.SetFont("cn", "", 12)
	pdf.AddPage()

	title := strings.TrimSpace(bankName)
	if title == "" {
		title = "试卷"
	}

	pdf.SetFont("cn", "", 18)
	pdf.CellFormat(0, 10, title, "", 1, "C", false, 0, "")
	pdf.SetFont("cn", "", 10)
	meta := fmt.Sprintf("题量：%d 题    生成时间：%s", len(questions), time.Now().Format("2006-01-02 15:04"))
	if strings.TrimSpace(chapterName) != "" {
		meta = "章节：" + strings.TrimSpace(chapterName) + "    " + meta
	}
	pdf.CellFormat(0, 7, meta, "", 1, "C", false, 0, "")
	pdf.Line(16, pdf.GetY()+2, 194, pdf.GetY()+2)
	pdf.Ln(8)

	pdf.SetFont("cn", "", 11)
	pdf.CellFormat(55, 8, "姓名：", "B", 0, "", false, 0, "")
	pdf.CellFormat(55, 8, "班级：", "B", 0, "", false, 0, "")
	pdf.CellFormat(55, 8, "得分：", "B", 1, "", false, 0, "")
	pdf.Ln(8)

	for index, question := range questions {
		writeQuestionPDF(pdf, index+1, question)
	}

	if includeAnswerSheet {
		pdf.AddPage()
		pdf.SetFont("cn", "", 16)
		pdf.CellFormat(0, 10, "参考答案与解析", "", 1, "C", false, 0, "")
		pdf.Ln(4)
		for index, question := range questions {
			writeAnswerPDF(pdf, index+1, question)
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeQuestionPDF(pdf *gofpdf.Fpdf, index int, question dto.BankQuestionVO) {
	pdf.SetFont("cn", "", 11)
	title := fmt.Sprintf("%d. 【%s】%s", index, questionTypeLabel(question.Type), stripPaperText(question.Title))
	pdf.MultiCell(0, 7, title, "", "L", false)

	options := cleanOptionList(question.Options)
	if len(options) > 0 {
		for optionIndex, option := range options {
			label := string(rune('A' + optionIndex))
			pdf.SetX(24)
			pdf.MultiCell(0, 6, fmt.Sprintf("%s. %s", label, stripPaperText(option)), "", "L", false)
		}
	}

	if normalizeQuestionType(question.Type) == "open" {
		for subIndex, sub := range question.SubQuestions {
			pdf.SetX(24)
			pdf.MultiCell(0, 6, fmt.Sprintf("小问 %d：%s", subIndex+1, stripPaperText(sub.Title)), "", "L", false)
			pdf.Ln(10)
		}
	}
	if normalizeQuestionType(question.Type) == "blank" || normalizeQuestionType(question.Type) == "open" {
		pdf.Ln(10)
	}
	pdf.Ln(3)
}

func writeAnswerPDF(pdf *gofpdf.Fpdf, index int, question dto.BankQuestionVO) {
	pdf.SetFont("cn", "", 10)
	pdf.MultiCell(0, 6, fmt.Sprintf("%d. 答案：%s", index, firstNonEmpty(stripPaperText(question.Answer), "-")), "", "L", false)
	if strings.TrimSpace(question.Analysis) != "" {
		pdf.SetX(22)
		pdf.MultiCell(0, 6, "解析："+stripPaperText(question.Analysis), "", "L", false)
	}
	for subIndex, sub := range question.SubQuestions {
		answer := firstNonEmpty(stripPaperText(sub.Answer), "-")
		pdf.SetX(22)
		pdf.MultiCell(0, 6, fmt.Sprintf("小问 %d 答案：%s", subIndex+1, answer), "", "L", false)
		if strings.TrimSpace(sub.Analysis) != "" {
			pdf.SetX(28)
			pdf.MultiCell(0, 6, "解析："+stripPaperText(sub.Analysis), "", "L", false)
		}
	}
	pdf.Ln(3)
}

func resolvePDFFontPath() (string, error) {
	candidates := []string{}
	if envPath := strings.TrimSpace(os.Getenv("BIGO_PDF_FONT")); envPath != "" {
		candidates = append(candidates, envPath)
	}
	candidates = append(candidates,
		`C:\Windows\Fonts\阿里巴巴普惠体 R.ttf`,
		`C:\Windows\Fonts\阿里巴巴普惠体 M.ttf`,
		`C:\Windows\Fonts\msyh.ttf`,
		`C:\Windows\Fonts\simsun.ttf`,
		"/usr/share/fonts/truetype/noto/NotoSansSC-Regular.ttf",
		"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
		"/usr/share/fonts/truetype/wqy/wqy-microhei.ttc",
	)

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", errors.New("未找到中文 PDF 字体，请设置 BIGO_PDF_FONT 指向可用的中文 TTF 字体文件")
}

func stripPaperText(value string) string {
	text := strings.TrimSpace(value)
	text = regexp.MustCompile(`!\[[^\]]*]\(([^)]+)\)`).ReplaceAllString(text, "（图片：$1）")
	text = regexp.MustCompile(`\[[^\]]+]\(([^)]+)\)`).ReplaceAllString(text, "$1")
	text = regexp.MustCompile("(?s)```.*?```").ReplaceAllString(text, "（代码略）")
	text = strings.ReplaceAll(text, "#", "")
	text = strings.ReplaceAll(text, "*", "")
	text = strings.ReplaceAll(text, "`", "")
	text = strings.ReplaceAll(text, ">", "")
	text = regexp.MustCompile(`[ \t]+`).ReplaceAllString(text, " ")
	return strings.TrimSpace(text)
}

func questionTypeLabel(questionType string) string {
	switch normalizeQuestionType(questionType) {
	case "multi":
		return "多选题"
	case "judge":
		return "判断题"
	case "blank":
		return "填空题"
	case "open":
		return "问答题"
	default:
		return "单选题"
	}
}

func dedupeInt64(values []int64) []int64 {
	seen := make(map[int64]struct{}, len(values))
	result := make([]int64, 0, len(values))
	for _, value := range values {
		if value <= 0 {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func sanitizeASCIIFilename(value string) string {
	normalized := regexp.MustCompile(`[^a-zA-Z0-9._-]+`).ReplaceAllString(value, "-")
	normalized = strings.Trim(normalized, "-._")
	if normalized == "" {
		return ""
	}
	if len(normalized) > 80 {
		return normalized[:80]
	}
	return normalized
}

func extractDocxText(data []byte) (string, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}

	for _, file := range reader.File {
		if file.Name != "word/document.xml" {
			continue
		}

		rc, err := file.Open()
		if err != nil {
			return "", err
		}
		defer rc.Close()

		xmlData, err := io.ReadAll(rc)
		if err != nil {
			return "", err
		}

		matches := regexp.MustCompile(`<w:t[^>]*>(.*?)</w:t>`).FindAllSubmatch(xmlData, -1)
		if len(matches) == 0 {
			return "", errors.New("docx 文本为空")
		}

		segments := make([]string, 0, len(matches))
		for _, match := range matches {
			if len(match) < 2 {
				continue
			}
			text := strings.TrimSpace(html.UnescapeString(string(match[1])))
			if text != "" {
				segments = append(segments, text)
			}
		}

		if len(segments) == 0 {
			return "", errors.New("docx 文本为空")
		}
		return strings.Join(segments, "\n"), nil
	}

	return "", errors.New("docx 缺少 word/document.xml")
}
