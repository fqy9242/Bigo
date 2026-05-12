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
	"path/filepath"
	"regexp"
	"strings"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
	"gorm.io/gorm"
)

type BankService struct{}

var DefaultBankService = &BankService{}

const maxAIImportFileSize = 8 << 20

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
	cat := model.CourseCategory{
		OwnerUserID: userID,
		SubjectID:   req.SubjectID,
		Name:        req.Name,
		Description: req.Description,
	}
	if err := repository.DB.Create(&cat).Error; err != nil {
		return nil, err
	}
	return &dto.CategoryVO{
		ID:          cat.ID,
		SubjectID:   cat.SubjectID,
		Name:        cat.Name,
		Description: cat.Description,
		Banks:       []dto.BankVO{},
	}, nil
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
	repository.DB.Where("bank_id = ?", bankID).Find(&items)
	var qVOs []dto.BankQuestionVO
	for _, item := range items {
		qVOs = append(qVOs, dto.BankQuestionVO{
			ID:        item.ID,
			Title:     item.QuestionTitle,
			Type:      item.QuestionType,
			Chapter:   firstNonEmpty(chapterName, item.QuestionChapter),
			Options:   parseOptionsFromDB(item.QuestionOptionsJSON),
			Analysis:  item.QuestionAnalysis,
			Answer:    item.CorrectAnswer,
			Completed: item.Completed,
			Correct:   item.CorrectFlag,
		})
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
	if questionType == "blank" {
		options = []string{}
	} else if len(options) < 2 {
		return nil, errors.New("选择题或判断题至少需要 2 个选项")
	}

	optionsJSON, err := json.Marshal(options)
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
		QuestionAnalysis:    strings.TrimSpace(req.Analysis),
		CorrectAnswer:       strings.TrimSpace(req.Answer),
	}

	if err := repository.DB.Create(&item).Error; err != nil {
		return nil, err
	}
	repository.DB.Model(&model.QuestionBank{}).Where("id = ?", bankID).UpdateColumn("total_count", gorm.Expr("total_count + ?", 1))

	return &dto.BankQuestionVO{
		ID:       item.ID,
		Title:    item.QuestionTitle,
		Type:     item.QuestionType,
		Chapter:  chapterName,
		Options:  options,
		Analysis: item.QuestionAnalysis,
		Answer:   item.CorrectAnswer,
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
	if questionType == "blank" {
		options = []string{}
	} else if len(options) < 2 {
		return nil, errors.New("选择题或判断题至少需要 2 个选项")
	}

	optionsJSON, err := json.Marshal(options)
	if err != nil {
		return nil, err
	}

	item.QuestionTitle = title
	item.QuestionType = questionType
	chapterName := s.resolveBankChapterName(userID, bank)
	item.QuestionChapter = chapterName
	item.QuestionOptionsJSON = string(optionsJSON)
	item.QuestionAnalysis = strings.TrimSpace(req.Analysis)
	item.CorrectAnswer = strings.TrimSpace(req.Answer)

	if err := repository.DB.Save(&item).Error; err != nil {
		return nil, err
	}

	return &dto.BankQuestionVO{
		ID:        item.ID,
		Title:     item.QuestionTitle,
		Type:      item.QuestionType,
		Chapter:   chapterName,
		Options:   options,
		Analysis:  item.QuestionAnalysis,
		Answer:    item.CorrectAnswer,
		Completed: item.Completed,
		Correct:   item.CorrectFlag,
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
	// 留空，后续引入 Excel 解析
	return &dto.QuestionImportResultVO{
		DetectedCount: 0,
		ImportedCount: 0,
		FailedCount:   0,
	}, nil
}

func (s *BankService) ParseQuestionsWithAI(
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
	return DefaultAiService.ParseQuestionImport(context.Background(), questionParts, answerParts, warnings)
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
	chapterName := s.resolveBankChapterName(userID, bank)

	err = repository.DB.Transaction(func(tx *gorm.DB) error {
		for index, question := range req.Questions {
			title := strings.TrimSpace(question.Title)
			if title == "" {
				result.FailedCount++
				result.FailureReasons = append(result.FailureReasons, fmt.Sprintf("第 %d 题缺少题干", index+1))
				continue
			}

			questionType := normalizeQuestionType(question.Type)
			options := cleanOptionList(question.Options)
			if questionType == "judge" && len(options) == 0 {
				options = []string{"正确", "错误"}
			}
			if questionType == "blank" {
				options = []string{}
			}
			if questionType != "blank" && len(options) < 2 {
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

			item := model.QuestionItem{
				BankID:              bankID,
				QuestionTitle:       title,
				QuestionType:        questionType,
				QuestionChapter:     chapterName,
				QuestionOptionsJSON: string(optionsJSON),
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

func (s *BankService) SubmitQuestion(userID int64, bankID int64, questionID int64, req dto.SubmitQuestionRequest) (*dto.SubmitQuestionResultVO, error) {
	var item model.QuestionItem
	if err := repository.DB.Where("id = ? AND bank_id = ?", questionID, bankID).First(&item).Error; err != nil {
		return nil, errors.New("题目不存在")
	}

	userAnswer := strings.TrimSpace(req.UserAnswer)
	if userAnswer == "" {
		userAnswer = strings.TrimSpace(req.SelectedOption)
	}

	correct := compareAnswer(item.CorrectAnswer, userAnswer, item.QuestionType)
	item.Completed = true
	item.CorrectFlag = &correct

	repository.DB.Save(&item)

	return &dto.SubmitQuestionResultVO{
		Correct:       correct,
		CorrectAnswer: item.CorrectAnswer,
		Analysis:      item.QuestionAnalysis,
	}, nil
}

func (s *BankService) DeleteBank(userID int64, bankID int64) error {
	return repository.DB.Where("id = ? AND owner_user_id = ?", bankID, userID).Delete(&model.QuestionBank{}).Error
}

func compareAnswer(correctAnswer string, userAnswer string, questionType string) bool {
	correct := strings.TrimSpace(correctAnswer)
	answer := strings.TrimSpace(userAnswer)
	if normalizeQuestionType(questionType) == "multi" {
		return normalizeChoiceAnswer(correct) == normalizeChoiceAnswer(answer)
	}
	return strings.EqualFold(correct, answer)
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
