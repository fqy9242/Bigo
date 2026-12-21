package service

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"image"
	"image/draw"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
	"github.com/jung-kurt/gofpdf"
	"gorm.io/gorm"
)

type BankService struct{}

var DefaultBankService = &BankService{}

const (
	maxAIImportFileSize    = 8 << 20
	maxAIAnswerFillBatch   = 50
	maxPaperImageSize      = 12 << 20
	maxPaperImagePixels    = 40_000_000
	manualWrongAnswerLabel = "未在系统作答（手动标记为错题）"
)

type bigoQuestionExportPayload struct {
	Format    string                  `json:"format"`
	Questions []dto.AIQuestionDraftVO `json:"questions"`
}

type paperQuestionSection struct {
	Type      string
	Label     string
	Questions []dto.BankQuestionVO
}

type paperPDFImage struct {
	name   string
	width  int
	height int
	err    error
}

type paperPDFRenderer struct {
	pdf    *gofpdf.Fpdf
	images map[string]paperPDFImage
}

var (
	paperMarkdownImagePattern = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)(?:\s+["'][^)]*["'])?\)`)
	paperMarkdownLinkPattern  = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	paperImageHTTPClient      = &http.Client{
		Timeout: 12 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("图片重定向次数过多")
			}
			return validatePaperImageURL(req.URL)
		},
	}
)

type bankProgressAggregate struct {
	BankID    int64
	Completed int64
	Correct   int64
}

func (s *BankService) ListBanks(userID int64, filter string) ([]dto.BankVO, error) {
	var banks []model.QuestionBank
	filter = strings.ToLower(strings.TrimSpace(filter))
	query := repository.DB.Model(&model.QuestionBank{})

	if filter == "public" {
		query = query.Where("is_public = ?", true)
	} else {
		query = query.Where("owner_user_id = ?", userID)
	}

	if filter == "favorite" {
		query = query.Where("favorite = ?", true)
	}

	if err := query.Order("updated_at desc").Find(&banks).Error; err != nil {
		return nil, err
	}

	var results []dto.BankVO

	// Get all subjects and categories for this user to map names
	ownerIDs := uniqueBankOwnerIDs(banks)
	var subjects []model.CourseSubject
	var categories []model.CourseCategory
	if len(ownerIDs) > 0 {
		repository.DB.Where("owner_user_id IN ?", ownerIDs).Find(&subjects)
		repository.DB.Where("owner_user_id IN ?", ownerIDs).Find(&categories)
	}

	subMap := make(map[int64]string)
	for _, subject := range subjects {
		subMap[subject.ID] = subject.Name
	}
	catMap := make(map[int64]model.CourseCategory)
	for _, c := range categories {
		catMap[c.ID] = c
	}

	bankIDs := make([]int64, 0, len(banks))
	for _, b := range banks {
		bankIDs = append(bankIDs, b.ID)
	}
	tagMap := s.listTagsByBankIDs(bankIDs)
	progressMap := s.listUserBankProgressStats(userID, bankIDs)

	for _, b := range banks {
		category := catMap[b.CategoryID]
		studiedCount, progress := bankProgressForUser(userID, b, progressMap[b.ID])
		results = append(results, dto.BankVO{
			ID:           b.ID,
			Name:         b.Name,
			SubjectID:    b.SubjectID,
			SubjectName:  subMap[b.SubjectID],
			CategoryID:   b.CategoryID,
			CategoryName: strings.TrimSpace(category.Name),
			Description:  b.Description,
			CoverURL:     b.CoverURL,
			Progress:     progress,
			StudiedCount: studiedCount,
			TotalCount:   b.TotalCount,
			Favorite:     b.Favorite,
			NeedReview:   b.NeedReview,
			IsPublic:     b.IsPublic,
			IsOwner:      b.OwnerUserID == userID,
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
	progressMap := s.listUserBankProgressStats(userID, bankIDs)

	catMap := make(map[int64][]dto.BankVO)
	for _, b := range banks {
		studiedCount, progress := bankProgressForUser(userID, b, progressMap[b.ID])
		catMap[b.CategoryID] = append(catMap[b.CategoryID], dto.BankVO{
			ID:           b.ID,
			Name:         b.Name,
			SubjectID:    b.SubjectID,
			CategoryID:   b.CategoryID,
			Description:  b.Description,
			Progress:     progress,
			StudiedCount: studiedCount,
			TotalCount:   b.TotalCount,
			IsPublic:     b.IsPublic,
			IsOwner:      true,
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

func (s *BankService) DeleteSubject(userID int64, subjectID int64) error {
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		var subject model.CourseSubject
		if err := tx.Where("id = ? AND owner_user_id = ?", subjectID, userID).First(&subject).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("科目不存在或无权限")
			}
			return err
		}

		var categoryCount int64
		if err := tx.Model(&model.CourseCategory{}).
			Where("subject_id = ? AND owner_user_id = ?", subjectID, userID).
			Count(&categoryCount).Error; err != nil {
			return err
		}

		var bankCount int64
		if err := tx.Model(&model.QuestionBank{}).
			Where("subject_id = ? AND owner_user_id = ?", subjectID, userID).
			Count(&bankCount).Error; err != nil {
			return err
		}
		if categoryCount > 0 || bankCount > 0 {
			return errors.New("科目下仍有章节或题库，请先清空后再删除")
		}

		return tx.Delete(&subject).Error
	})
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

		var bankIDs []int64
		if err := tx.Model(&model.QuestionBank{}).
			Where("category_id = ? AND owner_user_id = ?", categoryID, userID).
			Pluck("id", &bankIDs).Error; err != nil {
			return err
		}
		if len(bankIDs) > 0 {
			if err := tx.Unscoped().Where("bank_id IN ?", bankIDs).Delete(&model.PaperGrade{}).Error; err != nil {
				return err
			}
			if err := tx.Unscoped().Where("bank_id IN ?", bankIDs).Delete(&model.PaperExam{}).Error; err != nil {
				return err
			}
			if err := tx.Unscoped().Where("bank_id IN ?", bankIDs).Delete(&model.UserQuestionProgress{}).Error; err != nil {
				return err
			}
			if err := tx.Unscoped().Where("bank_id IN ?", bankIDs).Delete(&model.UserWrongQuestionBookmark{}).Error; err != nil {
				return err
			}
			if err := tx.Unscoped().Where("bank_id IN ?", bankIDs).Delete(&model.QuestionNote{}).Error; err != nil {
				return err
			}
			if err := tx.Where("bank_id IN ?", bankIDs).Delete(&model.QuestionBankTag{}).Error; err != nil {
				return err
			}
			if err := tx.Where("bank_id IN ?", bankIDs).Delete(&model.QuestionItem{}).Error; err != nil {
				return err
			}
			if err := tx.Where("id IN ? AND owner_user_id = ?", bankIDs, userID).
				Delete(&model.QuestionBank{}).Error; err != nil {
				return err
			}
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
		IsPublic:    req.IsPublic,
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
		IsPublic:    bank.IsPublic,
		IsOwner:     true,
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
		updates := map[string]interface{}{
			"name":        name,
			"subject_id":  subjectID,
			"category_id": categoryID,
			"description": strings.TrimSpace(req.Description),
			"cover_url":   strings.TrimSpace(req.CoverURL),
		}
		if req.IsPublic != nil {
			updates["is_public"] = *req.IsPublic
		}
		if err := tx.Model(&model.QuestionBank{}).
			Where("id = ? AND owner_user_id = ?", bankID, userID).
			Updates(updates).Error; err != nil {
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
		IsPublic:     bank.IsPublic,
		IsOwner:      true,
		Tags:         tags,
		UpdatedAt:    bank.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *BankService) GetBankDetail(userID int64, bankID int64) (*dto.BankDetailVO, error) {
	bank, err := s.ensureBankReadable(userID, bankID)
	if err != nil {
		return nil, err
	}

	chapterName := s.resolveBankChapterName(bank.OwnerUserID, bank)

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
	progressMap := s.listUserQuestionProgressMap(userID, bankID, questionIDs)
	wrongBookmarkMap := s.listUserWrongQuestionBookmarkMap(userID, bankID, questionIDs)

	qVOs := make([]dto.BankQuestionVO, 0, len(items))
	for _, item := range items {
		qVO := toBankQuestionVO(item, chapterName)
		applyQuestionProgress(&qVO, item, progressMap[item.ID], wrongBookmarkMap[item.ID])
		qVO.Note = noteMap[item.ID]
		qVOs = append(qVOs, qVO)
	}
	studiedCount, progress := bankProgressForUser(userID, *bank, s.getUserBankProgressStats(userID, bankID))

	return &dto.BankDetailVO{
		BankVO: dto.BankVO{
			ID:           bank.ID,
			Name:         bank.Name,
			SubjectID:    bank.SubjectID,
			CategoryID:   bank.CategoryID,
			CategoryName: chapterName,
			Description:  bank.Description,
			CoverURL:     bank.CoverURL,
			Progress:     progress,
			StudiedCount: studiedCount,
			TotalCount:   bank.TotalCount,
			Favorite:     bank.Favorite,
			NeedReview:   bank.NeedReview,
			IsPublic:     bank.IsPublic,
			IsOwner:      bank.OwnerUserID == userID,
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
	bank, err := s.ensureBankReadable(userID, bankID)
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

	query := repository.DB.Model(&model.QuestionItem{}).Where("question_item.bank_id = ?", bankID)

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
		completedSubQuery := repository.DB.Model(&model.UserQuestionProgress{}).
			Select("question_id").
			Where("user_id = ? AND bank_id = ? AND completed = ?", userID, bankID, true)
		query = query.Where("id NOT IN (?)", completedSubQuery)
	case "correct":
		query = query.Joins(
			"JOIN user_question_progress uq_status ON uq_status.question_id = question_item.id AND uq_status.user_id = ? AND uq_status.bank_id = ?",
			userID,
			bankID,
		).Where("uq_status.completed = ? AND uq_status.correct_flag = ?", true, true)
	case "wrong":
		wrongProgressSubQuery := repository.DB.Model(&model.UserQuestionProgress{}).
			Select("question_id").
			Where("user_id = ? AND bank_id = ? AND completed = ? AND correct_flag = ?", userID, bankID, true, false)
		bookmarkSubQuery := repository.DB.Model(&model.UserWrongQuestionBookmark{}).
			Select("question_id").
			Where("user_id = ? AND bank_id = ?", userID, bankID)
		query = query.Where("question_item.id IN (?) OR question_item.id IN (?)", wrongProgressSubQuery, bookmarkSubQuery)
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
		query = query.Joins(
			"LEFT JOIN user_question_progress uq_sort ON uq_sort.question_id = question_item.id AND uq_sort.user_id = ? AND uq_sort.bank_id = ?",
			userID,
			bankID,
		)
		query = query.Joins(
			"LEFT JOIN user_wrong_question_bookmark uq_bookmark_sort ON uq_bookmark_sort.question_id = question_item.id AND uq_bookmark_sort.user_id = ? AND uq_bookmark_sort.bank_id = ? AND uq_bookmark_sort.deleted_at IS NULL",
			userID,
			bankID,
		)
		order = "CASE WHEN uq_bookmark_sort.id IS NOT NULL OR uq_sort.correct_flag = 0 THEN 0 WHEN uq_sort.correct_flag = 1 THEN 1 ELSE 2 END asc, question_item.id asc"
	case "unanswered_first":
		query = query.Joins(
			"LEFT JOIN user_question_progress uq_sort ON uq_sort.question_id = question_item.id AND uq_sort.user_id = ? AND uq_sort.bank_id = ?",
			userID,
			bankID,
		)
		order = "CASE WHEN uq_sort.completed IS NULL OR uq_sort.completed = 0 THEN 0 WHEN uq_sort.correct_flag = 0 THEN 1 ELSE 2 END asc, question_item.id asc"
	}

	var items []model.QuestionItem
	if err := query.
		Order(order).
		Offset((page - 1) * size).
		Limit(size).
		Find(&items).Error; err != nil {
		return nil, err
	}

	chapterName := s.resolveBankChapterName(bank.OwnerUserID, bank)
	questionIDs := make([]int64, 0, len(items))
	for _, item := range items {
		questionIDs = append(questionIDs, item.ID)
	}
	progressMap := s.listUserQuestionProgressMap(userID, bankID, questionIDs)
	wrongBookmarkMap := s.listUserWrongQuestionBookmarkMap(userID, bankID, questionIDs)
	records := make([]dto.BankQuestionVO, 0, len(items))
	for _, item := range items {
		qVO := toBankQuestionVO(item, chapterName)
		applyQuestionProgress(&qVO, item, progressMap[item.ID], wrongBookmarkMap[item.ID])
		records = append(records, qVO)
	}

	return &dto.QuestionPageVO{
		Records: records,
		Current: page,
		Size:    size,
		Total:   total,
	}, nil
}

func (s *BankService) SearchQuestions(
	userID int64,
	page int,
	size int,
	keyword string,
	questionType string,
	bankID int64,
) (*dto.QuestionSearchPageVO, error) {
	page, size, keyword = normalizeQuestionSearchInput(page, size, keyword)

	bankQuery := repository.DB.Model(&model.QuestionBank{}).
		Where("owner_user_id = ? OR is_public = ?", userID, true)
	if bankID > 0 {
		bankQuery = bankQuery.Where("id = ?", bankID)
	}

	var banks []model.QuestionBank
	if err := bankQuery.Find(&banks).Error; err != nil {
		return nil, err
	}
	if len(banks) == 0 {
		return &dto.QuestionSearchPageVO{
			Records: []dto.QuestionSearchItemVO{},
			Current: page,
			Size:    size,
			Keyword: keyword,
		}, nil
	}

	bankIDs := make([]int64, 0, len(banks))
	bankMap := make(map[int64]model.QuestionBank, len(banks))
	subjectIDs := make([]int64, 0, len(banks))
	categoryIDs := make([]int64, 0, len(banks))
	for _, bank := range banks {
		bankIDs = append(bankIDs, bank.ID)
		bankMap[bank.ID] = bank
		if bank.SubjectID > 0 {
			subjectIDs = append(subjectIDs, bank.SubjectID)
		}
		if bank.CategoryID > 0 {
			categoryIDs = append(categoryIDs, bank.CategoryID)
		}
	}

	query := repository.DB.Model(&model.QuestionItem{}).Where("bank_id IN ?", bankIDs)
	if keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where(
			"question_title LIKE ? OR question_chapter LIKE ? OR question_options_json LIKE ? OR question_analysis LIKE ? OR correct_answer LIKE ?",
			like,
			like,
			like,
			like,
			like,
		)
	}
	if rawType := strings.ToLower(strings.TrimSpace(questionType)); rawType != "" && rawType != "all" {
		query = query.Where("question_type = ?", normalizeQuestionType(rawType))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var items []model.QuestionItem
	if err := query.Order("id desc").Offset((page - 1) * size).Limit(size).Find(&items).Error; err != nil {
		return nil, err
	}

	subjectNames := make(map[int64]string)
	if len(subjectIDs) > 0 {
		var subjects []model.CourseSubject
		if err := repository.DB.Where("id IN ?", subjectIDs).Find(&subjects).Error; err != nil {
			return nil, err
		}
		for _, subject := range subjects {
			subjectNames[subject.ID] = strings.TrimSpace(subject.Name)
		}
	}
	categoryNames := make(map[int64]string)
	if len(categoryIDs) > 0 {
		var categories []model.CourseCategory
		if err := repository.DB.Where("id IN ?", categoryIDs).Find(&categories).Error; err != nil {
			return nil, err
		}
		for _, category := range categories {
			categoryNames[category.ID] = strings.TrimSpace(category.Name)
		}
	}

	questionIDsByBank := make(map[int64][]int64)
	for _, item := range items {
		questionIDsByBank[item.BankID] = append(questionIDsByBank[item.BankID], item.ID)
	}
	progressByBank := make(map[int64]map[int64]model.UserQuestionProgress)
	wrongBookmarksByBank := make(map[int64]map[int64]bool)
	for currentBankID, questionIDs := range questionIDsByBank {
		progressByBank[currentBankID] = s.listUserQuestionProgressMap(userID, currentBankID, questionIDs)
		wrongBookmarksByBank[currentBankID] = s.listUserWrongQuestionBookmarkMap(userID, currentBankID, questionIDs)
	}

	records := make([]dto.QuestionSearchItemVO, 0, len(items))
	for _, item := range items {
		bank := bankMap[item.BankID]
		categoryName := categoryNames[bank.CategoryID]
		question := toBankQuestionVO(item, categoryName)
		applyQuestionProgress(
			&question,
			item,
			progressByBank[item.BankID][item.ID],
			wrongBookmarksByBank[item.BankID][item.ID],
		)
		records = append(records, dto.QuestionSearchItemVO{
			BankQuestionVO: question,
			BankID:         bank.ID,
			BankName:       bank.Name,
			SubjectName:    subjectNames[bank.SubjectID],
			CategoryName:   categoryName,
		})
	}

	return &dto.QuestionSearchPageVO{
		Records: records,
		Current: page,
		Size:    size,
		Total:   total,
		Keyword: keyword,
	}, nil
}

func normalizeQuestionSearchInput(page int, size int, keyword string) (int, int, string) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 12
	}
	if size > 50 {
		size = 50
	}
	keyword = strings.TrimSpace(keyword)
	if runes := []rune(keyword); len(runes) > 100 {
		keyword = string(runes[:100])
	}
	return page, size, keyword
}

func (s *BankService) GetPracticeOverview(userID int64, bankID int64) (*dto.PracticeOverviewVO, error) {
	if _, err := s.ensureBankReadable(userID, bankID); err != nil {
		return nil, err
	}
	var total int64
	if err := repository.DB.Model(&model.QuestionItem{}).Where("bank_id = ?", bankID).Count(&total).Error; err != nil {
		return nil, err
	}
	stats := s.getUserBankProgressStats(userID, bankID)
	return &dto.PracticeOverviewVO{
		TotalQuestions: int(total),
		StudiedCount:   int(stats.Completed),
		CorrectCount:   int(stats.Correct),
		WrongCount:     int(stats.Completed - stats.Correct),
		AccuracyRate:   percentage(stats.Correct, stats.Completed),
	}, nil
}

func (s *BankService) ResetPractice(userID int64, bankID int64) error {
	bank, err := s.ensureBankReadable(userID, bankID)
	if err != nil {
		return err
	}
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().
			Where("user_id = ? AND bank_id = ?", userID, bankID).
			Delete(&model.UserQuestionProgress{}).Error; err != nil {
			return err
		}
		if bank.OwnerUserID == userID {
			return tx.Model(&model.QuestionItem{}).Where("bank_id = ?", bankID).Updates(map[string]interface{}{
				"completed":    false,
				"correct_flag": nil,
			}).Error
		}
		return nil
	})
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

	chapterName := firstNonEmpty(strings.TrimSpace(req.Chapter), s.resolveBankChapterName(userID, bank))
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
	chapterName := firstNonEmpty(strings.TrimSpace(req.Chapter), s.resolveBankChapterName(userID, bank))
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
		if err := tx.Unscoped().
			Where("bank_id = ? AND question_id = ?", bankID, questionID).
			Delete(&model.UserQuestionProgress{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().
			Where("bank_id = ? AND question_id = ?", bankID, questionID).
			Delete(&model.UserWrongQuestionBookmark{}).Error; err != nil {
			return err
		}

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

func (s *BankService) AddQuestionToWrongBook(userID int64, bankID int64, questionID int64) (*dto.WrongBookStatusVO, error) {
	if _, err := s.ensureBankReadable(userID, bankID); err != nil {
		return nil, err
	}
	question, err := s.getBankQuestion(bankID, questionID)
	if err != nil {
		return nil, err
	}
	targetBook, err := DefaultWrongBookService.ensureCaptureBook(userID, wrongBookSourceManual)
	if err != nil {
		return nil, err
	}

	wasCompleted := false
	markedWrong := false
	var createdRecord *model.UserQuestionAnswerRecord
	if err := repository.DB.Transaction(func(tx *gorm.DB) error {
		bookmark := model.UserWrongQuestionBookmark{
			UserID:     userID,
			BankID:     bankID,
			QuestionID: questionID,
		}
		bookmarkResult := tx.Unscoped().
			Where("user_id = ? AND bank_id = ? AND question_id = ?", userID, bankID, questionID).
			FirstOrCreate(&bookmark)
		if bookmarkResult.Error != nil {
			return bookmarkResult.Error
		}
		bookmarkWasRemoved := bookmark.DeletedAt.Valid
		if bookmarkWasRemoved {
			bookmark.DeletedAt = gorm.DeletedAt{}
			if err := tx.Unscoped().Save(&bookmark).Error; err != nil {
				return err
			}
		}

		var progress model.UserQuestionProgress
		progressErr := tx.
			Where("user_id = ? AND bank_id = ? AND question_id = ?", userID, bankID, questionID).
			First(&progress).Error
		if progressErr != nil && !errors.Is(progressErr, gorm.ErrRecordNotFound) {
			return progressErr
		}
		wasCompleted = progressErr == nil && progress.Completed
		alreadyMarkedWrong := !bookmarkWasRemoved && !progress.WrongBookDismissed && bookmarkResult.RowsAffected == 0 &&
			progressErr == nil &&
			progress.Completed &&
			progress.CorrectFlag != nil &&
			!*progress.CorrectFlag &&
			progress.SelectedAnswer == manualWrongAnswerLabel
		markedWrong = !alreadyMarkedWrong
		if markedWrong {
			answerRecord := markQuestionManuallyWrong(&progress, userID, question)
			if errors.Is(progressErr, gorm.ErrRecordNotFound) {
				if err := tx.Create(&progress).Error; err != nil {
					return err
				}
			} else if err := tx.Save(&progress).Error; err != nil {
				return err
			}
			if err := tx.Create(&answerRecord).Error; err != nil {
				return err
			}
			createdRecord = &answerRecord
			if err := DefaultDailyQuestionService.MarkProgressIfAssigned(tx, userID, bankID, questionID); err != nil {
				return err
			}
		}

		_, err := DefaultWrongBookService.upsertLinkedQuestion(
			tx,
			userID,
			*targetBook,
			question,
			wrongBookSourceManual,
			markedWrong,
		)
		return err
	}); err != nil {
		return nil, err
	}
	if markedWrong {
		if err := s.refreshUserPracticeStats(userID, !wasCompleted); err != nil {
			return nil, err
		}
	}

	return &dto.WrongBookStatusVO{
		QuestionID:     questionID,
		InWrongBook:    true,
		WrongBookID:    targetBook.ID,
		WrongBookName:  targetBook.Name,
		Completed:      true,
		Correct:        false,
		SelectedOption: manualWrongAnswerLabel,
		CorrectAnswer:  question.CorrectAnswer,
		Record:         toQuestionAnswerRecordVOOrNil(createdRecord),
	}, nil
}

func toQuestionAnswerRecordVOOrNil(record *model.UserQuestionAnswerRecord) *dto.QuestionAnswerRecordVO {
	if record == nil {
		return nil
	}
	return toQuestionAnswerRecordVO(*record)
}

func markQuestionManuallyWrong(
	progress *model.UserQuestionProgress,
	userID int64,
	question model.QuestionItem,
) model.UserQuestionAnswerRecord {
	wrong := false
	progress.UserID = userID
	progress.BankID = question.BankID
	progress.QuestionID = question.ID
	progress.Completed = true
	progress.CorrectFlag = &wrong
	progress.SelectedAnswer = manualWrongAnswerLabel
	progress.WrongBookDismissed = false
	return model.UserQuestionAnswerRecord{
		UserID:        userID,
		BankID:        question.BankID,
		QuestionID:    question.ID,
		UserAnswer:    manualWrongAnswerLabel,
		Correct:       false,
		CorrectAnswer: question.CorrectAnswer,
	}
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

func (s *BankService) ExportPaperPDF(userID int64, bankID int64, req dto.ExportPaperPDFRequest) ([]byte, string, string, error) {
	bank, err := s.ensureBankReadable(userID, bankID)
	if err != nil {
		return nil, "", "", err
	}
	if len(req.QuestionIDs) == 0 {
		return nil, "", "", errors.New("请选择要导出的题目")
	}

	orderedIDs := dedupeInt64(req.QuestionIDs)
	var items []model.QuestionItem
	if err := repository.DB.Where("bank_id = ? AND id IN ?", bankID, orderedIDs).Find(&items).Error; err != nil {
		return nil, "", "", err
	}
	if len(items) == 0 {
		return nil, "", "", errors.New("没有可导出的题目")
	}

	itemMap := make(map[int64]model.QuestionItem, len(items))
	for _, item := range items {
		itemMap[item.ID] = item
	}

	chapterName := s.resolveBankChapterName(bank.OwnerUserID, bank)
	questions := make([]dto.BankQuestionVO, 0, len(orderedIDs))
	for _, id := range orderedIDs {
		item, ok := itemMap[id]
		if !ok {
			continue
		}
		questions = append(questions, toBankQuestionVO(item, chapterName))
	}
	if len(questions) == 0 {
		return nil, "", "", errors.New("没有可导出的题目")
	}
	questions = paperQuestionsInRenderOrder(questions)

	scores, totalScore, hasConfiguredScores, err := resolvePaperQuestionScores(questions, req.TypeScores, req.QuestionScores)
	if err != nil {
		return nil, "", "", err
	}
	paperCode, err := generatePaperCode()
	if err != nil {
		return nil, "", "", err
	}
	options := paperBuildOptions{
		IncludeAnswerSheet:   req.IncludeAnswerSheet,
		IncludeInlineAnswers: req.IncludeInlineAnswers,
		PaperCode:            paperCode,
		QuestionScores:       scores,
		TotalScore:           totalScore,
		HasConfiguredScores:  hasConfiguredScores,
	}
	data, err := buildPaperPDF(bank.Name, chapterName, questions, options)
	if err != nil {
		return nil, "", "", err
	}
	exportedQuestionIDs := make([]int64, 0, len(questions))
	for _, question := range questions {
		exportedQuestionIDs = append(exportedQuestionIDs, question.ID)
	}
	if err := persistPaperExam(userID, bankID, bank.Name, paperCode, exportedQuestionIDs, questions, scores, totalScore, hasConfiguredScores); err != nil {
		return nil, "", "", err
	}

	return data, paperExportFilename(bank.Name, paperCode, time.Now()), paperCode, nil
}

func (s *BankService) ExportWrongBookPDF(
	userID int64,
	bankID int64,
	req dto.ExportWrongBookPDFRequest,
) ([]byte, string, string, int, error) {
	bank, err := s.ensureBankReadable(userID, bankID)
	if err != nil {
		return nil, "", "", 0, err
	}

	wrongProgressSubQuery := repository.DB.Model(&model.UserQuestionProgress{}).
		Select("question_id").
		Where("user_id = ? AND bank_id = ? AND completed = ? AND correct_flag = ? AND wrong_book_dismissed = ?", userID, bankID, true, false, false)
	bookmarkSubQuery := repository.DB.Model(&model.UserWrongQuestionBookmark{}).
		Select("question_id").
		Where("user_id = ? AND bank_id = ?", userID, bankID)

	var questionIDs []int64
	if err := repository.DB.Model(&model.QuestionItem{}).
		Where("bank_id = ?", bankID).
		Where("id IN (?) OR id IN (?)", wrongProgressSubQuery, bookmarkSubQuery).
		Order("sort_no asc, id asc").
		Pluck("id", &questionIDs).Error; err != nil {
		return nil, "", "", 0, err
	}
	if len(questionIDs) == 0 {
		return nil, "", "", 0, errors.New("当前题库还没有错题")
	}

	data, _, paperCode, err := s.ExportPaperPDF(userID, bankID, dto.ExportPaperPDFRequest{
		QuestionIDs:        questionIDs,
		IncludeAnswerSheet: req.IncludeAnswerSheet,
	})
	if err != nil {
		return nil, "", "", 0, err
	}

	return data, paperExportFilename(bank.Name+"-wrong-book", paperCode, time.Now()), paperCode, len(questionIDs), nil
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
	if _, err := s.ensureBankReadable(userID, bankID); err != nil {
		return nil, err
	}

	var item model.QuestionItem
	if err := repository.DB.Where("id = ? AND bank_id = ?", questionID, bankID).First(&item).Error; err != nil {
		return nil, errors.New("题目不存在")
	}
	var existingProgress model.UserQuestionProgress
	progressErr := repository.DB.Where("user_id = ? AND bank_id = ? AND question_id = ?", userID, bankID, questionID).
		First(&existingProgress).Error
	if progressErr != nil && !errors.Is(progressErr, gorm.ErrRecordNotFound) {
		return nil, progressErr
	}
	wasCompleted := progressErr == nil && existingProgress.Completed
	manuallyAdded, err := s.isQuestionManuallyAddedToWrongBook(userID, bankID, questionID)
	if err != nil {
		return nil, err
	}

	evaluation, err := resolvePracticeAnswer(ctx, item, req, DefaultAiService.GradeOpenQuestion)
	if err != nil {
		return nil, err
	}
	userAnswer, correct := evaluation.UserAnswer, evaluation.Correct
	correctAnswer, analysis := evaluation.CorrectAnswer, evaluation.Analysis
	aiScore, aiFeedback := evaluation.AIScore, evaluation.AIFeedback
	answerRecord := model.UserQuestionAnswerRecord{
		UserID:          userID,
		BankID:          bankID,
		QuestionID:      questionID,
		UserAnswer:      userAnswer,
		Correct:         correct,
		CorrectAnswer:   correctAnswer,
		AIScore:         aiScore,
		AIFeedback:      aiFeedback,
		GradingMethod:   evaluation.GradingMethod,
		DurationSeconds: clampStudyDuration(req.DurationSeconds),
	}
	if err := repository.DB.Transaction(func(tx *gorm.DB) error {
		if errors.Is(progressErr, gorm.ErrRecordNotFound) {
			existingProgress = model.UserQuestionProgress{
				UserID:         userID,
				BankID:         bankID,
				QuestionID:     questionID,
				Completed:      true,
				CorrectFlag:    &correct,
				SelectedAnswer: userAnswer,
			}
			if err := tx.Create(&existingProgress).Error; err != nil {
				return err
			}
		} else {
			existingProgress.Completed = true
			existingProgress.CorrectFlag = &correct
			existingProgress.SelectedAnswer = userAnswer
			existingProgress.WrongBookDismissed = false
			if err := tx.Save(&existingProgress).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(&answerRecord).Error; err != nil {
			return err
		}
		if err := DefaultDailyQuestionService.MarkProgressIfAssigned(tx, userID, bankID, questionID); err != nil {
			return err
		}
		if err := DefaultWrongBookService.recordQuestionResult(tx, userID, item, correct); err != nil {
			return err
		}
		return s.refreshUserPracticeStatsWithDB(tx, userID, !wasCompleted)
	}); err != nil {
		return nil, err
	}
	return &dto.SubmitQuestionResultVO{
		QuestionID:     item.ID,
		Completed:      true,
		Correct:        correct,
		SelectedOption: userAnswer,
		CorrectAnswer:  correctAnswer,
		Analysis:       analysis,
		AIScore:        aiScore,
		AIFeedback:     aiFeedback,
		GradingMethod:  evaluation.GradingMethod,
		InWrongBook:    questionIsInWrongBook(true, &correct, manuallyAdded),
		Record:         toQuestionAnswerRecordVO(answerRecord),
	}, nil
}

func (s *BankService) ListQuestionAnswerRecords(
	userID int64,
	bankID int64,
	questionID int64,
	limit int,
) ([]dto.QuestionAnswerRecordVO, error) {
	if _, err := s.ensureBankReadable(userID, bankID); err != nil {
		return nil, err
	}

	var questionCount int64
	if err := repository.DB.Model(&model.QuestionItem{}).
		Where("id = ? AND bank_id = ?", questionID, bankID).
		Count(&questionCount).Error; err != nil {
		return nil, err
	}
	if questionCount == 0 {
		return nil, errors.New("题目不存在")
	}

	var records []model.UserQuestionAnswerRecord
	if err := repository.DB.
		Where("user_id = ? AND bank_id = ? AND question_id = ?", userID, bankID, questionID).
		Order("created_at desc, id desc").
		Limit(normalizeAnswerRecordLimit(limit)).
		Find(&records).Error; err != nil {
		return nil, err
	}

	result := make([]dto.QuestionAnswerRecordVO, 0, len(records))
	for _, record := range records {
		result = append(result, *toQuestionAnswerRecordVO(record))
	}
	return result, nil
}

func normalizeAnswerRecordLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func toQuestionAnswerRecordVO(record model.UserQuestionAnswerRecord) *dto.QuestionAnswerRecordVO {
	return &dto.QuestionAnswerRecordVO{
		ID:              record.ID,
		QuestionID:      record.QuestionID,
		UserAnswer:      record.UserAnswer,
		Correct:         record.Correct,
		CorrectAnswer:   record.CorrectAnswer,
		AIScore:         record.AIScore,
		AIFeedback:      record.AIFeedback,
		GradingMethod:   record.GradingMethod,
		DurationSeconds: record.DurationSeconds,
		AnsweredAt:      record.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}

func (s *BankService) refreshBankPracticeStats(bankID int64) error {
	var total int64
	if err := repository.DB.Model(&model.QuestionItem{}).
		Where("bank_id = ?", bankID).
		Count(&total).Error; err != nil {
		return err
	}

	var studied int64
	if err := repository.DB.Model(&model.QuestionItem{}).
		Where("bank_id = ? AND completed = ?", bankID, true).
		Count(&studied).Error; err != nil {
		return err
	}

	progress := 0
	if total > 0 {
		progress = int(studied * 100 / total)
	}

	return repository.DB.Model(&model.QuestionBank{}).
		Where("id = ?", bankID).
		Updates(map[string]interface{}{
			"studied_count": int(studied),
			"total_count":   int(total),
			"progress":      progress,
		}).Error
}

func (s *BankService) refreshUserPracticeStats(userID int64, countQuestion bool) error {
	return s.refreshUserPracticeStatsWithDB(repository.DB, userID, countQuestion)
}

func (s *BankService) refreshUserPracticeStatsWithDB(db *gorm.DB, userID int64, countQuestion bool) error {
	today := time.Now()
	studyDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())

	var daily model.UserStudyDaily
	err := db.Where("user_id = ? AND study_date = ?", userID, studyDate).First(&daily).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		daily = model.UserStudyDaily{
			UserID:    userID,
			StudyDate: studyDate,
		}
		if err := db.Create(&daily).Error; err != nil {
			return err
		}
	}

	updates := map[string]interface{}{}
	if countQuestion {
		updates["questions_count"] = gorm.Expr("questions_count + ?", 1)
	}
	if len(updates) > 0 {
		if err := db.Model(&model.UserStudyDaily{}).
			Where("id = ?", daily.ID).
			Updates(updates).Error; err != nil {
			return err
		}
	}

	return s.recalculateUserPracticeSummaryWithDB(db, userID, studyDate)
}

func (s *BankService) recalculateUserPracticeSummary(userID int64, studyDate time.Time) error {
	return s.recalculateUserPracticeSummaryWithDB(repository.DB, userID, studyDate)
}

func (s *BankService) recalculateUserPracticeSummaryWithDB(db *gorm.DB, userID int64, studyDate time.Time) error {
	totalCompleted, totalCorrect, err := DefaultUserService.questionStatsWithDB(db, userID, time.Time{}, time.Time{})
	if err != nil {
		return err
	}
	accuracyRate := percentage(totalCorrect, totalCompleted)

	now := time.Now()
	currentWeekCompleted, _, err := DefaultUserService.questionStatsWithDB(db, userID, now.AddDate(0, 0, -7), time.Time{})
	if err != nil {
		return err
	}
	previousWeekCompleted, _, err := DefaultUserService.questionStatsWithDB(db, userID, now.AddDate(0, 0, -14), now.AddDate(0, 0, -7))
	if err != nil {
		return err
	}

	var studyDays int64
	if err := db.Model(&model.UserStudyDaily{}).
		Where("user_id = ? AND (questions_count > 0 OR study_seconds > 0 OR study_hours > 0)", userID).
		Distinct("study_date").
		Count(&studyDays).Error; err != nil {
		return err
	}

	var todayDaily model.UserStudyDaily
	if err := db.Where("user_id = ? AND study_date = ?", userID, studyDate).First(&todayDaily).Error; err != nil {
		return err
	}
	defeatRate := estimateDefeatRate(todayDaily.QuestionsCount, accuracyRate)

	if err := db.Model(&model.UserStudyDaily{}).
		Where("id = ?", todayDaily.ID).
		Update("defeat_rate", defeatRate).Error; err != nil {
		return err
	}

	return db.Model(&model.UserAccount{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"total_questions": int(totalCompleted),
			"accuracy_rate":   accuracyRate,
			"weekly_growth":   growthPercent(currentWeekCompleted, previousWeekCompleted),
			"study_days":      int(studyDays),
		}).Error
}

func clampStudyDuration(seconds int) int {
	if seconds < 0 {
		return 0
	}
	if seconds > 2*60*60 {
		return 2 * 60 * 60
	}
	return seconds
}

func estimateDefeatRate(todayQuestions int, accuracyRate float64) float64 {
	if todayQuestions <= 0 {
		return 0
	}
	volumeScore := math.Min(float64(todayQuestions)*2.5, 35)
	accuracyScore := accuracyRate * 0.65
	return math.Min(99.9, math.Round((volumeScore+accuracyScore)*10)/10)
}

func (s *BankService) GenerateQuestionAIExplanation(
	ctx context.Context,
	userID int64,
	bankID int64,
	questionID int64,
) (*dto.QuestionAIExplanationVO, error) {
	if _, err := s.ensureBankReadable(userID, bankID); err != nil {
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

func (s *BankService) FillMissingAnswersWithAI(
	ctx context.Context,
	userID int64,
	bankID int64,
	req dto.FillMissingAnswersRequest,
) (*dto.FillMissingAnswersResultVO, error) {
	if _, err := s.ensureBankAccess(userID, bankID); err != nil {
		return nil, err
	}
	if !req.ConfirmExternalAI {
		return nil, errors.New("请先确认允许将缺少答案的题干和题图发送给当前配置的外部 AI 服务")
	}

	limit := req.Limit
	if limit <= 0 || limit > maxAIAnswerFillBatch {
		limit = maxAIAnswerFillBatch
	}
	missingCondition := "bank_id = ? AND (correct_answer IS NULL OR TRIM(correct_answer) = '')"
	var missingCount int64
	if err := repository.DB.Model(&model.QuestionItem{}).
		Where(missingCondition, bankID).
		Count(&missingCount).Error; err != nil {
		return nil, err
	}
	if missingCount == 0 {
		return &dto.FillMissingAnswersResultVO{}, nil
	}

	var items []model.QuestionItem
	if err := repository.DB.Where(missingCondition, bankID).
		Order("sort_no asc, id asc").
		Limit(limit).
		Find(&items).Error; err != nil {
		return nil, err
	}
	questions := make([]aiAnswerQuestion, 0, len(items))
	for _, item := range items {
		questions = append(questions, aiAnswerQuestion{
			ID:           item.ID,
			Title:        item.QuestionTitle,
			Type:         item.QuestionType,
			Chapter:      item.QuestionChapter,
			Options:      parseOptionsFromDB(item.QuestionOptionsJSON),
			SubQuestions: parseOpenSubQuestionsFromDB(item.SubQuestionsJSON),
		})
	}

	suggestions, failures, err := DefaultAiService.GenerateMissingAnswers(ctx, questions)
	if err != nil {
		return nil, err
	}
	filledCount := 0
	for _, suggestion := range suggestions {
		result := repository.DB.Model(&model.QuestionItem{}).
			Where("id = ? AND "+missingCondition, suggestion.QuestionID, bankID).
			Update("correct_answer", suggestion.Answer)
		if result.Error != nil {
			failures = append(failures, fmt.Sprintf("题目 %d：保存答案失败", suggestion.QuestionID))
			continue
		}
		if result.RowsAffected == 0 {
			failures = append(failures, fmt.Sprintf("题目 %d：答案已被其他操作更新，本次未覆盖", suggestion.QuestionID))
			continue
		}
		filledCount++
	}

	var remainingCount int64
	if err := repository.DB.Model(&model.QuestionItem{}).
		Where(missingCondition, bankID).
		Count(&remainingCount).Error; err != nil {
		return nil, err
	}
	processedCount := len(items)
	failureCount := processedCount - filledCount
	if failureCount < 0 {
		failureCount = 0
	}
	if len(failures) > 20 {
		failures = append(failures[:20], fmt.Sprintf("另有 %d 条失败原因未展示", len(failures)-20))
	}

	return &dto.FillMissingAnswersResultVO{
		MissingCount:   missingCount,
		ProcessedCount: processedCount,
		FilledCount:    filledCount,
		FailedCount:    failureCount,
		RemainingCount: remainingCount,
		FailureReasons: failures,
	}, nil
}

func (s *BankService) GetQuestionNote(userID int64, bankID int64, questionID int64) (*dto.QuestionNoteVO, error) {
	if _, err := s.ensureBankReadable(userID, bankID); err != nil {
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
	if _, err := s.ensureBankReadable(userID, bankID); err != nil {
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
	if _, err := s.ensureBankReadable(userID, bankID); err != nil {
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

			questionChapter := firstNonEmpty(strings.TrimSpace(question.Chapter), chapterName)
			item := model.QuestionItem{
				BankID:              bankID,
				QuestionTitle:       title,
				QuestionType:        questionType,
				QuestionChapter:     questionChapter,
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
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND owner_user_id = ?", bankID, userID).
			First(&model.QuestionBank{}).Error; err != nil {
			return errors.New("题库不存在或无权限")
		}
		if err := tx.Unscoped().Where("bank_id = ?", bankID).Delete(&model.PaperGrade{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("bank_id = ?", bankID).Delete(&model.PaperExam{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("bank_id = ?", bankID).Delete(&model.UserQuestionProgress{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("bank_id = ?", bankID).Delete(&model.UserWrongQuestionBookmark{}).Error; err != nil {
			return err
		}
		if err := tx.Unscoped().Where("bank_id = ?", bankID).Delete(&model.QuestionNote{}).Error; err != nil {
			return err
		}
		if err := tx.Where("bank_id = ?", bankID).Delete(&model.QuestionBankTag{}).Error; err != nil {
			return err
		}
		if err := tx.Where("bank_id = ?", bankID).Delete(&model.QuestionItem{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ? AND owner_user_id = ?", bankID, userID).Delete(&model.QuestionBank{}).Error
	})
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
	if isObjectivePaperQuestion(questionType) {
		return objectivePaperAnswerMatches(answer, correct, questionType)
	}
	return strings.EqualFold(correct, answer)
}

func toBankQuestionVO(item model.QuestionItem, chapterName string) dto.BankQuestionVO {
	return dto.BankQuestionVO{
		ID:            item.ID,
		Title:         item.QuestionTitle,
		Type:          item.QuestionType,
		Chapter:       firstNonEmpty(item.QuestionChapter, chapterName),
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
		return r == ',' || r == '，' || r == '、' || r == ';' || r == '；' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
	cleaned := make([]string, 0, len(parts))
	seen := make(map[string]bool, len(parts))
	appendLabel := func(label string) {
		if label == "" || seen[label] {
			return
		}
		seen[label] = true
		cleaned = append(cleaned, label)
	}
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		if isCompactChoiceLabels(trimmed) {
			for _, r := range trimmed {
				appendLabel(string(r))
			}
		} else {
			appendLabel(trimmed)
		}
	}
	sort.Strings(cleaned)
	return strings.Join(cleaned, ",")
}

func isCompactChoiceLabels(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func (s *BankService) ensureBankAccess(userID int64, bankID int64) (*model.QuestionBank, error) {
	var bank model.QuestionBank
	if err := repository.DB.Where("id = ? AND owner_user_id = ?", bankID, userID).First(&bank).Error; err != nil {
		return nil, errors.New("题库不存在或无权限")
	}
	return &bank, nil
}

func (s *BankService) ensureBankReadable(userID int64, bankID int64) (*model.QuestionBank, error) {
	var bank model.QuestionBank
	if err := repository.DB.
		Where("id = ? AND (owner_user_id = ? OR is_public = ?)", bankID, userID, true).
		First(&bank).Error; err != nil {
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

func (s *BankService) listUserBankProgressStats(userID int64, bankIDs []int64) map[int64]bankProgressAggregate {
	result := make(map[int64]bankProgressAggregate)
	if len(bankIDs) == 0 {
		return result
	}

	var rows []bankProgressAggregate
	if err := repository.DB.Model(&model.UserQuestionProgress{}).
		Select("bank_id, COUNT(*) AS completed, COALESCE(SUM(CASE WHEN correct_flag = ? THEN 1 ELSE 0 END), 0) AS correct", true).
		Where("user_id = ? AND bank_id IN ? AND completed = ?", userID, bankIDs, true).
		Group("bank_id").
		Scan(&rows).Error; err != nil {
		return result
	}
	for _, row := range rows {
		result[row.BankID] = row
	}
	return result
}

func (s *BankService) getUserBankProgressStats(userID int64, bankID int64) bankProgressAggregate {
	stats := s.listUserBankProgressStats(userID, []int64{bankID})
	return stats[bankID]
}

func (s *BankService) listUserQuestionProgressMap(userID int64, bankID int64, questionIDs []int64) map[int64]model.UserQuestionProgress {
	result := make(map[int64]model.UserQuestionProgress)
	if len(questionIDs) == 0 {
		return result
	}

	var progresses []model.UserQuestionProgress
	if err := repository.DB.
		Where("user_id = ? AND bank_id = ? AND question_id IN ?", userID, bankID, questionIDs).
		Find(&progresses).Error; err != nil {
		return result
	}
	for _, progress := range progresses {
		result[progress.QuestionID] = progress
	}
	return result
}

func (s *BankService) listUserWrongQuestionBookmarkMap(userID int64, bankID int64, questionIDs []int64) map[int64]bool {
	result := make(map[int64]bool)
	if len(questionIDs) == 0 {
		return result
	}

	var bookmarks []model.UserWrongQuestionBookmark
	if err := repository.DB.
		Where("user_id = ? AND bank_id = ? AND question_id IN ?", userID, bankID, questionIDs).
		Find(&bookmarks).Error; err != nil {
		return result
	}
	for _, bookmark := range bookmarks {
		result[bookmark.QuestionID] = true
	}
	return result
}

func (s *BankService) isQuestionManuallyAddedToWrongBook(userID int64, bankID int64, questionID int64) (bool, error) {
	var count int64
	if err := repository.DB.Model(&model.UserWrongQuestionBookmark{}).
		Where("user_id = ? AND bank_id = ? AND question_id = ?", userID, bankID, questionID).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func bankProgressForUser(userID int64, bank model.QuestionBank, stats bankProgressAggregate) (int, int) {
	if stats.Completed == 0 {
		if bank.OwnerUserID != userID {
			return 0, 0
		}
		return bank.StudiedCount, bank.Progress
	}
	total := bank.TotalCount
	if total <= 0 {
		return int(stats.Completed), 0
	}
	progress := int(stats.Completed * 100 / int64(total))
	if progress > 100 {
		progress = 100
	}
	return int(stats.Completed), progress
}

func applyQuestionProgress(
	vo *dto.BankQuestionVO,
	item model.QuestionItem,
	progress model.UserQuestionProgress,
	manuallyAdded bool,
) {
	if progress.ID == 0 {
		vo.Completed = item.Completed
		vo.Correct = item.CorrectFlag
	} else {
		vo.Completed = progress.Completed
		vo.Correct = progress.CorrectFlag
	}
	vo.InWrongBook = !progress.WrongBookDismissed && questionIsInWrongBook(vo.Completed, vo.Correct, manuallyAdded)
}

func questionIsInWrongBook(completed bool, correct *bool, manuallyAdded bool) bool {
	return manuallyAdded || (completed && correct != nil && !*correct)
}

func uniqueBankOwnerIDs(banks []model.QuestionBank) []int64 {
	seen := make(map[int64]struct{}, len(banks))
	result := make([]int64, 0, len(banks))
	for _, bank := range banks {
		if bank.OwnerUserID == 0 {
			continue
		}
		if _, ok := seen[bank.OwnerUserID]; ok {
			continue
		}
		seen[bank.OwnerUserID] = struct{}{}
		result = append(result, bank.OwnerUserID)
	}
	return result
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
				Data:    data,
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

		if ext == ".doc" {
			warnings = append(warnings, fmt.Sprintf("%s 是旧版 Word .doc 文件，暂不支持直接解析，请另存为 .docx 或转为清晰图片", header.Filename))
			continue
		}

		if ext == ".pdf" || contentType == "application/pdf" {
			text, err := extractPDFText(data)
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("%s PDF 文本抽取失败，请导出为图片逐页上传或转换为 docx/txt: %s", header.Filename, err.Error()))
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
	switch ext {
	case ".json":
		content := strings.TrimSpace(string(data))
		if content == "" {
			return nil, errors.New("导入文件为空")
		}
		return parseQuestionExportJSON(content)
	case ".md", ".markdown":
		content := strings.TrimSpace(string(data))
		if content == "" {
			return nil, errors.New("导入文件为空")
		}
		if questions, err := parseQuestionExportMarkdown(content); err == nil {
			return questions, nil
		}
		return parseExamBaoQuestionText(content)
	case ".txt":
		return parseExamBaoQuestionText(string(data))
	case ".docx":
		text, err := extractDocxText(data)
		if err != nil {
			return nil, fmt.Errorf("docx 文本抽取失败: %w", err)
		}
		return parseExamBaoQuestionText(text)
	case ".pdf":
		text, err := extractPDFText(data)
		if err != nil {
			return nil, fmt.Errorf("PDF 文本抽取失败，请转为清晰图片或 docx 后使用 AI 导入: %w", err)
		}
		return parseExamBaoQuestionText(text)
	default:
		return nil, errors.New("当前普通导入支持题目管理导出的 JSON/Markdown，以及考试宝格式的 docx/pdf/txt 文件")
	}
}

func parseExamBaoQuestionText(content string) ([]dto.AIQuestionDraftVO, error) {
	lines := normalizeImportTextLines(content)
	questions := make([]dto.AIQuestionDraftVO, 0)
	var current *dto.AIQuestionDraftVO
	lastOptionIndex := -1
	inAnalysis := false

	flush := func() {
		if current == nil {
			return
		}
		current.Title = strings.TrimSpace(current.Title)
		current.Analysis = strings.TrimSpace(current.Analysis)
		current.Options = cleanOptionList(current.Options)
		current.Type = inferExamBaoQuestionType(current.Options, current.Answer)
		current.Answer = normalizeExamBaoAnswer(current.Answer, current.Options)
		if current.Title != "" {
			current.TempID = fmt.Sprintf("doc-%d", len(questions)+1)
			questions = append(questions, *current)
		}
	}

	questionPattern := regexp.MustCompile(`^\s*(\d+)[.．、]\s*(.+)$`)
	optionPattern := regexp.MustCompile(`^\s*([A-Ha-hＡ-Ｈａ-ｈ])[.．、]\s*(.+)$`)
	answerPattern := regexp.MustCompile(`^\s*(?:答案|参考答案|正确答案)\s*[:：]\s*(.+)$`)
	analysisPattern := regexp.MustCompile(`^\s*(?:解析|答案解析|题目解析)\s*[:：]\s*(.*)$`)

	for _, line := range lines {
		if match := questionPattern.FindStringSubmatch(line); len(match) == 3 {
			flush()
			current = &dto.AIQuestionDraftVO{
				Title: strings.TrimSpace(match[2]),
			}
			lastOptionIndex = -1
			inAnalysis = false
			continue
		}
		if current == nil {
			continue
		}

		if match := answerPattern.FindStringSubmatch(line); len(match) == 2 {
			current.Answer = strings.TrimSpace(match[1])
			inAnalysis = false
			continue
		}
		if match := analysisPattern.FindStringSubmatch(line); len(match) == 2 {
			current.Analysis = appendTextLine(current.Analysis, match[1])
			inAnalysis = true
			continue
		}
		if match := optionPattern.FindStringSubmatch(line); len(match) == 3 && !inAnalysis {
			current.Options = append(current.Options, strings.TrimSpace(match[2]))
			lastOptionIndex = len(current.Options) - 1
			continue
		}

		if inAnalysis {
			current.Analysis = appendTextLine(current.Analysis, line)
			continue
		}
		if current.Answer == "" && lastOptionIndex >= 0 && lastOptionIndex < len(current.Options) {
			current.Options[lastOptionIndex] = appendTextLine(current.Options[lastOptionIndex], line)
			continue
		}
		current.Title = appendTextLine(current.Title, line)
	}
	flush()

	if len(questions) == 0 {
		return nil, errors.New("未识别到考试宝格式题目，请确认文件包含“1. 题干 / A. 选项 / 答案：X”结构")
	}
	return questions, nil
}

func normalizeImportTextLines(content string) []string {
	content = strings.ReplaceAll(content, "\u00a0", " ")
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")
	rawLines := strings.Split(content, "\n")
	lines := make([]string, 0, len(rawLines))
	for _, line := range rawLines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

func appendTextLine(base string, line string) string {
	line = strings.TrimSpace(line)
	if line == "" {
		return strings.TrimSpace(base)
	}
	if strings.TrimSpace(base) == "" {
		return line
	}
	return strings.TrimSpace(base) + "\n" + line
}

func inferExamBaoQuestionType(options []string, answer string) string {
	if len(options) == 0 {
		return "blank"
	}
	if len(options) == 2 && isJudgeOptionPair(options[0], options[1]) {
		return "judge"
	}
	if len(extractExamBaoAnswerLabels(answer)) > 1 {
		return "multi"
	}
	return "single"
}

func isJudgeOptionPair(first string, second string) bool {
	left := normalizeJudgeOptionText(first)
	right := normalizeJudgeOptionText(second)
	return (left == "true" && right == "false") || (left == "false" && right == "true")
}

func normalizeJudgeOptionText(value string) string {
	text := strings.TrimSpace(value)
	text = strings.Trim(text, "。．. ")
	switch text {
	case "对", "正确", "是", "√", "T", "True", "true", "TRUE":
		return "true"
	case "错", "错误", "否", "×", "X", "False", "false", "FALSE":
		return "false"
	default:
		return strings.ToLower(text)
	}
}

func normalizeExamBaoAnswer(answer string, options []string) string {
	value := strings.TrimSpace(answer)
	value = strings.Trim(value, "。．.：: ")
	if labels := extractExamBaoAnswerLabels(value); len(labels) > 0 {
		return strings.Join(labels, ",")
	}
	if len(options) == 2 && isJudgeOptionPair(options[0], options[1]) {
		normalizedAnswer := normalizeJudgeOptionText(value)
		if normalizedAnswer != "" {
			if normalizedAnswer == normalizeJudgeOptionText(options[0]) {
				return "A"
			}
			if normalizedAnswer == normalizeJudgeOptionText(options[1]) {
				return "B"
			}
		}
	}
	return value
}

func extractExamBaoAnswerLabels(answer string) []string {
	labelOnlyPattern := regexp.MustCompile(`(?i)^[\s,，、;；/\\|（）()\[\]【】.．:：\-]*[A-HＡ-Ｈａ-ｈ](?:[\s,，、;；/\\|（）()\[\]【】.．:：\-]*[A-HＡ-Ｈａ-ｈ])*[\s,，、;；/\\|（）()\[\]【】.．:：\-]*$`)
	if !labelOnlyPattern.MatchString(strings.TrimSpace(answer)) {
		return nil
	}
	normalized := strings.ToUpper(strings.Map(func(r rune) rune {
		if r >= 'Ａ' && r <= 'Ｚ' {
			return r - 'Ａ' + 'A'
		}
		if r >= 'ａ' && r <= 'ｚ' {
			return r - 'ａ' + 'A'
		}
		return r
	}, answer))
	labels := make([]string, 0)
	seen := make(map[rune]struct{})
	for _, r := range normalized {
		if r < 'A' || r > 'H' {
			continue
		}
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		labels = append(labels, string(r))
	}
	return labels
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

func buildPaperGofpdf(bankName string, chapterName string, questions []dto.BankQuestionVO, options paperBuildOptions) ([]byte, error) {
	fontPath, err := resolvePDFFontPath()
	if err != nil {
		return nil, err
	}
	boldFontPath := resolvePDFBoldFontPath(fontPath)
	sections := buildPaperQuestionSections(questions)
	title := strings.TrimSpace(bankName)
	if title == "" {
		title = "试卷"
	}
	generatedAt := time.Now()

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(18, 18, 18)
	pdf.SetAutoPageBreak(true, 18)
	pdf.SetFontLocation(filepath.Dir(fontPath))
	pdf.AddUTF8Font("cn", "", filepath.Base(fontPath))
	pdf.SetFontLocation(filepath.Dir(boldFontPath))
	pdf.AddUTF8Font("cn", "B", filepath.Base(boldFontPath))
	pdf.SetTitle(title, true)
	pdf.SetAuthor("Bigo", true)
	pdf.SetCreator("Bigo 智能题库", true)
	pdf.AliasNbPages("")
	pdf.SetHeaderFuncMode(func() {
		if pdf.PageNo() <= 1 {
			return
		}
		pdf.SetY(8)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetFont("cn", "", 8.5)
		pdf.CellFormat(116, 5, fitPaperText(pdf, title, 112), "", 0, "L", false, 0, "")
		paperCode := strings.TrimSpace(options.PaperCode)
		if paperCode != "" {
			pdf.CellFormat(58, 5, "试卷编号："+paperCode, "", 1, "R", false, 0, "")
		} else {
			pdf.Ln(5)
		}
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.2)
		pdf.Line(18, 14.5, 192, 14.5)
		pdf.SetY(18)
		resetPaperPDFColors(pdf)
	}, true)
	pdf.SetFooterFunc(func() {
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.2)
		pdf.Line(18, 282.5, 192, 282.5)
		pdf.SetY(-13)
		pdf.SetTextColor(0, 0, 0)
		pdf.SetFont("cn", "", 8.5)
		pdf.CellFormat(0, 6, fmt.Sprintf("第 %d / {nb} 页", pdf.PageNo()), "", 0, "C", false, 0, "")
		resetPaperPDFColors(pdf)
	})
	pdf.AddPage()
	renderer := &paperPDFRenderer{pdf: pdf, images: make(map[string]paperPDFImage)}

	writePaperCover(pdf, title, chapterName, len(questions), generatedAt, options)

	questionIndex := 1
	for sectionIndex, section := range sections {
		firstQuestion := section.Questions[0]
		firstPrefix, firstTitle := paperQuestionHeading(questionIndex, firstQuestion, options.IncludeInlineAnswers, options.QuestionScores[firstQuestion.ID])
		firstQuestionHeight := estimatePaperQuestionLeadHeight(
			pdf,
			firstQuestion,
			firstPrefix,
			firstTitle,
			options.IncludeInlineAnswers,
			options.QuestionScores[firstQuestion.ID],
		)
		writePaperSectionHeader(pdf, sectionIndex+1, section, options.QuestionScores, firstQuestionHeight)
		for _, question := range section.Questions {
			writeQuestionPDF(renderer, questionIndex, question, options.IncludeInlineAnswers, options.QuestionScores[question.ID])
			questionIndex++
		}
	}

	if options.IncludeAnswerSheet {
		pdf.AddPage()
		writePaperAnswerTitle(pdf, title, options.PaperCode)
		answerIndex := 1
		for sectionIndex, section := range sections {
			writePaperSectionHeader(pdf, sectionIndex+1, section, options.QuestionScores, 24)
			for _, question := range section.Questions {
				writeAnswerPDF(renderer, answerIndex, question)
				answerIndex++
			}
		}
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writePaperCover(
	pdf *gofpdf.Fpdf,
	title string,
	chapterName string,
	questionCount int,
	generatedAt time.Time,
	options paperBuildOptions,
) {
	paperCode := strings.TrimSpace(options.PaperCode)
	if paperCode != "" {
		if qrData, qrErr := buildPaperReviewQRPNG(paperCode); qrErr == nil && len(qrData) > 0 {
			const qrSize = 16.0
			qrName := "paper-review-qr-" + paperCode
			imageOptions := gofpdf.ImageOptions{ImageType: "PNG", ReadDpi: false}
			if pdf.RegisterImageOptionsReader(qrName, imageOptions, bytes.NewReader(qrData)) != nil {
				reviewURL := buildPaperReviewURL(paperCode)
				pdf.ImageOptions(qrName, 18, 5, qrSize, qrSize, false, imageOptions, 0, reviewURL)
				pdf.SetXY(18, 21.2)
				pdf.SetTextColor(0, 0, 0)
				pdf.SetFont("cn", "", 6)
				pdf.CellFormat(qrSize, 3, "扫码阅卷 / 查分", "", 0, "C", false, 0, reviewURL)
			}
		}
		if barcodeData, barcodeErr := buildPaperBarcodePNG(paperCode); barcodeErr == nil && len(barcodeData) > 0 {
			const barcodeWidth = 50.0
			const barcodeHeight = 9.0
			barcodeName := "paper-barcode-" + paperCode
			imageOptions := gofpdf.ImageOptions{ImageType: "PNG", ReadDpi: false}
			if pdf.RegisterImageOptionsReader(barcodeName, imageOptions, bytes.NewReader(barcodeData)) != nil {
				barcodeX := 192 - barcodeWidth
				pdf.ImageOptions(barcodeName, barcodeX, 6, barcodeWidth, barcodeHeight, false, imageOptions, 0, "")
				pdf.SetXY(barcodeX, 15.2)
				pdf.SetTextColor(0, 0, 0)
				pdf.SetFont("cn", "", 6.5)
				pdf.CellFormat(barcodeWidth, 3, "试卷编号："+paperCode, "", 0, "C", false, 0, "")
			}
		}
	}
	pdf.SetY(27)
	pdf.SetTextColor(0, 0, 0)
	pdf.SetFont("cn", "B", 18)
	pdf.MultiCell(0, 10, title, "", "C", false)
	pdf.Ln(2)

	metaParts := make([]string, 0, 4)
	if chapter := strings.TrimSpace(chapterName); chapter != "" {
		metaParts = append(metaParts, "范围："+chapter)
	}
	metaParts = append(metaParts, fmt.Sprintf("共 %d 题", questionCount))
	if options.HasConfiguredScores {
		metaParts = append(metaParts, "满分 "+formatPaperScore(options.TotalScore)+" 分")
	}
	metaParts = append(metaParts, "生成日期 "+generatedAt.Format("2006-01-02"))

	meta := strings.Join(metaParts, "        ")
	pdf.SetFont("cn", "", 9.5)
	pdf.SetTextColor(0, 0, 0)
	pdf.SetX(18)
	pdf.MultiCell(174, 5, meta, "", "C", false)
	ruleY := pdf.GetY() + 2.5
	pdf.SetDrawColor(0, 0, 0)
	pdf.SetLineWidth(0.25)
	pdf.Line(18, ruleY, 192, ruleY)
	pdf.SetY(ruleY + 7)
	resetPaperPDFColors(pdf)
}

func writePaperAnswerTitle(pdf *gofpdf.Fpdf, title string, paperCode string) {
	pdf.SetY(23)
	pdf.SetTextColor(0, 0, 0)
	pdf.SetFont("cn", "B", 18)
	pdf.CellFormat(0, 10, "参考答案与解析", "", 1, "C", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.SetFont("cn", "", 9)
	subtitle := title
	if code := strings.TrimSpace(paperCode); code != "" {
		subtitle += "        试卷编号：" + code
	}
	pdf.CellFormat(0, 6, fitPaperText(pdf, subtitle, 170), "", 1, "C", false, 0, "")
	pdf.SetDrawColor(0, 0, 0)
	pdf.SetLineWidth(0.25)
	pdf.Line(18, pdf.GetY()+2, 192, pdf.GetY()+2)
	pdf.Ln(8)
	resetPaperPDFColors(pdf)
}

func resetPaperPDFColors(pdf *gofpdf.Fpdf) {
	pdf.SetTextColor(0, 0, 0)
	pdf.SetDrawColor(0, 0, 0)
	pdf.SetFillColor(255, 255, 255)
}

func fitPaperText(pdf *gofpdf.Fpdf, value string, maxWidth float64) string {
	value = strings.TrimSpace(value)
	if value == "" || pdf.GetStringWidth(value) <= maxWidth {
		return value
	}
	runes := []rune(value)
	for len(runes) > 0 {
		candidate := strings.TrimSpace(string(runes)) + "…"
		if pdf.GetStringWidth(candidate) <= maxWidth {
			return candidate
		}
		runes = runes[:len(runes)-1]
	}
	return "…"
}

func buildPaperQuestionSections(questions []dto.BankQuestionVO) []paperQuestionSection {
	typeRank := map[string]int{
		"single": 0,
		"multi":  1,
		"judge":  2,
		"blank":  3,
		"open":   4,
	}

	sections := make(map[string]*paperQuestionSection, len(typeRank))
	sectionOrder := make([]string, 0, len(typeRank))
	for _, question := range questions {
		questionType := normalizeQuestionType(question.Type)
		section, ok := sections[questionType]
		if !ok {
			section = &paperQuestionSection{
				Type:  questionType,
				Label: questionTypeLabel(questionType),
			}
			sections[questionType] = section
			sectionOrder = append(sectionOrder, questionType)
		}
		section.Questions = append(section.Questions, question)
	}

	sort.SliceStable(sectionOrder, func(i, j int) bool {
		leftRank, leftKnown := typeRank[sectionOrder[i]]
		rightRank, rightKnown := typeRank[sectionOrder[j]]
		if leftKnown && rightKnown {
			return leftRank < rightRank
		}
		if leftKnown != rightKnown {
			return leftKnown
		}
		return sectionOrder[i] < sectionOrder[j]
	})

	result := make([]paperQuestionSection, 0, len(sectionOrder))
	for _, questionType := range sectionOrder {
		result = append(result, *sections[questionType])
	}
	return result
}

func writePaperSectionHeader(
	pdf *gofpdf.Fpdf,
	sectionIndex int,
	section paperQuestionSection,
	scores map[int64]float64,
	leadingContentHeight float64,
) {
	if len(section.Questions) == 0 {
		return
	}
	sectionScore := 0.0
	for _, question := range section.Questions {
		sectionScore += scores[question.ID]
	}
	header := fmt.Sprintf("%s、%s（共 %d 题）", chineseSectionNumber(sectionIndex), section.Label, len(section.Questions))
	if sectionScore > 0 {
		header = fmt.Sprintf("%s、%s（共 %d 题，共 %s 分）", chineseSectionNumber(sectionIndex), section.Label, len(section.Questions), formatPaperScore(sectionScore))
	}
	ensurePaperVerticalSpace(pdf, 12.5+leadingContentHeight)
	x := 18.0
	y := pdf.GetY()
	pdf.SetXY(x, y)
	pdf.SetTextColor(0, 0, 0)
	pdf.SetDrawColor(0, 0, 0)
	pdf.SetLineWidth(0.25)
	pdf.SetFont("cn", "B", 12)
	pdf.CellFormat(174, 9.5, header, "B", 1, "L", false, 0, "")
	pdf.Ln(3)
	resetPaperPDFColors(pdf)
}

func chineseSectionNumber(index int) string {
	numbers := []string{"一", "二", "三", "四", "五", "六", "七", "八", "九", "十"}
	if index >= 1 && index <= len(numbers) {
		return numbers[index-1]
	}
	return fmt.Sprintf("%d", index)
}

func writeQuestionPDF(renderer *paperPDFRenderer, index int, question dto.BankQuestionVO, includeInlineAnswer bool, score float64) {
	pdf := renderer.pdf
	prefix, title := paperQuestionHeading(index, question, includeInlineAnswer, score)
	_, wroteInlineAnswerInTitle := paperInlineAnswer(question, includeInlineAnswer)
	ensurePaperVerticalSpace(pdf, estimatePaperQuestionLeadHeight(pdf, question, prefix, title, includeInlineAnswer, score))
	renderer.writeLabeledMarkdown(prefix, title, 18, 6.5, 10.5)
	pdf.Ln(1)

	options := cleanOptionList(question.Options)
	if len(options) > 0 {
		writePaperOptions(renderer, options)
	}

	if normalizeQuestionType(question.Type) == "open" {
		subAnswerHeight := paperOpenSubAnswerHeight(score, len(question.SubQuestions))
		for subIndex, sub := range question.SubQuestions {
			pdf.SetFont("cn", "", 10)
			renderer.writeLabeledMarkdown(fmt.Sprintf("（%d）", subIndex+1), sub.Title, 24, 6.2, 10)
			if includeInlineAnswer && strings.TrimSpace(sub.Answer) != "" {
				renderer.writeLabeledMarkdown("参考答案：", sub.Answer, 28, 6, 9.5)
			} else {
				writePaperAnswerArea(pdf, subAnswerHeight)
			}
		}
	}
	if includeInlineAnswer && !wroteInlineAnswerInTitle {
		if strings.TrimSpace(question.Answer) != "" {
			renderer.writeLabeledMarkdown("参考答案：", question.Answer, 24, 6, 9.5)
		}
	}
	questionType := normalizeQuestionType(question.Type)
	if questionType == "open" && len(question.SubQuestions) == 0 && !includeInlineAnswer {
		writePaperAnswerArea(pdf, paperOpenAnswerHeight(score))
	} else if questionType == "blank" && !includeInlineAnswer {
		pdf.Ln(6)
	}
	pdf.Ln(4)
}

func paperQuestionHeading(index int, question dto.BankQuestionVO, includeInlineAnswer bool, score float64) (string, string) {
	inlineAnswer, wroteInlineAnswerInTitle := paperInlineAnswer(question, includeInlineAnswer)
	title := strings.TrimSpace(question.Title)
	if wroteInlineAnswerInTitle {
		title += "（" + inlineAnswer + "）"
	}
	prefix := fmt.Sprintf("%d. ", index)
	if score > 0 {
		prefix = fmt.Sprintf("%d. （%s 分） ", index, formatPaperScore(score))
	}
	return prefix, title
}

func (renderer *paperPDFRenderer) writeLabeledMarkdown(prefix string, value string, x float64, lineHeight float64, fontSize float64) {
	pdf := renderer.pdf
	y := pdf.GetY()
	pdf.SetFont("cn", "B", fontSize)
	prefixWidth := pdf.GetStringWidth(prefix) + 1
	pdf.SetXY(x, y)
	pdf.CellFormat(prefixWidth, lineHeight, prefix, "", 0, "L", false, 0, "")
	pdf.SetFont("cn", "", fontSize)
	pdf.SetXY(x+prefixWidth, y)
	renderer.writeMarkdown("", value, x+prefixWidth, lineHeight)
}

func writePaperOptions(renderer *paperPDFRenderer, options []string) {
	pdf := renderer.pdf
	pdf.SetFont("cn", "", 10)
	const (
		x          = 27.0
		lineHeight = 6.2
		gap        = 6.0
	)
	pageWidth, _ := pdf.GetPageSize()
	_, _, right, _ := pdf.GetMargins()
	contentWidth := pageWidth - right - x
	columnWidth := (contentWidth - gap) / 2
	twoColumns := paperOptionsUseTwoColumns(pdf, options, columnWidth)

	if !twoColumns {
		for optionIndex, option := range options {
			label := string(rune('A' + optionIndex))
			renderer.writeMarkdown(label+". ", option, x, lineHeight)
		}
		return
	}

	for optionIndex, option := range options {
		column := optionIndex % 2
		if column == 0 {
			pdf.SetX(x)
		}
		label := string(rune('A'+optionIndex)) + ". "
		pdf.CellFormat(columnWidth, lineHeight, label+stripPaperText(option), "", 0, "L", false, 0, "")
		if column == 0 {
			pdf.SetX(x + columnWidth + gap)
		} else {
			pdf.Ln(lineHeight)
		}
	}
	if len(options)%2 != 0 {
		pdf.Ln(lineHeight)
	}
}

func paperOptionsUseTwoColumns(pdf *gofpdf.Fpdf, options []string, columnWidth float64) bool {
	if len(options) < 2 {
		return false
	}
	for optionIndex, option := range options {
		if paperMarkdownImagePattern.MatchString(option) || strings.Contains(option, "\n") {
			return false
		}
		label := string(rune('A'+optionIndex)) + ". "
		if pdf.GetStringWidth(label+stripPaperText(option)) > columnWidth-2 {
			return false
		}
	}
	return true
}

func estimatePaperQuestionLeadHeight(
	pdf *gofpdf.Fpdf,
	question dto.BankQuestionVO,
	prefix string,
	title string,
	includeInlineAnswer bool,
	score float64,
) float64 {
	pdf.SetFont("cn", "B", 10.5)
	prefixWidth := pdf.GetStringWidth(prefix) + 1
	pdf.SetFont("cn", "", 10.5)
	pageWidth, _ := pdf.GetPageSize()
	_, _, right, _ := pdf.GetMargins()
	lines := pdf.SplitText(stripPaperText(title), pageWidth-right-18-prefixWidth)
	height := math.Max(1, float64(len(lines)))*6.5 + 3

	options := cleanOptionList(question.Options)
	if len(options) > 0 {
		contentWidth := pageWidth - right - 27
		columnWidth := (contentWidth - 6) / 2
		optionRows := float64(len(options))
		if paperOptionsUseTwoColumns(pdf, options, columnWidth) {
			optionRows = math.Ceil(float64(len(options)) / 2)
		}
		height += optionRows * 6.2
	}
	questionType := normalizeQuestionType(question.Type)
	if questionType == "open" && !includeInlineAnswer {
		if len(question.SubQuestions) == 0 {
			height += paperOpenAnswerHeight(score)
		} else {
			pdf.SetFont("cn", "", 10)
			subAnswerHeight := paperOpenSubAnswerHeight(score, len(question.SubQuestions))
			for _, sub := range question.SubQuestions {
				subLines := pdf.SplitText(stripPaperText(sub.Title), pageWidth-right-36)
				height += math.Max(1, float64(len(subLines)))*6.2 + subAnswerHeight
			}
		}
	} else if questionType == "blank" && !includeInlineAnswer {
		height += 6
	}
	return height + 5
}

func paperOpenAnswerHeight(score float64) float64 {
	if score <= 0 {
		return 56
	}
	return paperScoredAnswerHeight(score, 42, 112)
}

func paperOpenSubAnswerHeight(score float64, subQuestionCount int) float64 {
	if score <= 0 || subQuestionCount <= 0 {
		return 35
	}
	return paperScoredAnswerHeight(score/float64(subQuestionCount), 28, 70)
}

func paperScoredAnswerHeight(score float64, minimum float64, maximum float64) float64 {
	const answerLineHeight = 7.0
	lineCount := math.Ceil(score * 0.7)
	return math.Min(maximum, math.Max(minimum, lineCount*answerLineHeight))
}

func writePaperAnswerArea(pdf *gofpdf.Fpdf, height float64) {
	if height <= 0 {
		return
	}
	ensurePaperVerticalSpace(pdf, height+2)
	startY := pdf.GetY() + 1
	pdf.SetY(startY + height)
}

func ensurePaperVerticalSpace(pdf *gofpdf.Fpdf, requiredHeight float64) {
	_, pageHeight := pdf.GetPageSize()
	_, top, _, bottom := pdf.GetMargins()
	availableHeight := pageHeight - top - bottom
	if requiredHeight < availableHeight && pdf.GetY()+requiredHeight > pageHeight-bottom {
		pdf.AddPage()
	}
}

func formatPaperScore(score float64) string {
	return strconv.FormatFloat(roundPaperScore(score), 'f', -1, 64)
}

func formatPaperQuestionTitle(index int, question dto.BankQuestionVO, includeInlineAnswer bool) (string, bool) {
	title := fmt.Sprintf("%d. %s", index, stripPaperText(question.Title))
	answer, inline := paperInlineAnswer(question, includeInlineAnswer)
	if !inline {
		return title, false
	}
	return fmt.Sprintf("%s（%s）", title, answer), true
}

func paperInlineAnswer(question dto.BankQuestionVO, includeInlineAnswer bool) (string, bool) {
	if !includeInlineAnswer || paperMarkdownImagePattern.MatchString(question.Answer) {
		return "", false
	}
	answer := stripPaperText(question.Answer)
	if answer == "" || countRunes(answer) > 40 || strings.Contains(answer, "\n") {
		return "", false
	}
	return answer, true
}

func countRunes(value string) int {
	return len([]rune(value))
}

func writeAnswerPDF(renderer *paperPDFRenderer, index int, question dto.BankQuestionVO) {
	pdf := renderer.pdf
	ensurePaperVerticalSpace(pdf, 24)
	pdf.SetFont("cn", "", 9.5)
	renderer.writeLabeledMarkdown(fmt.Sprintf("%d. 答案：", index), firstNonEmpty(question.Answer, "-"), 18, 6.2, 9.5)
	if strings.TrimSpace(question.Analysis) != "" {
		renderer.writeLabeledMarkdown("解析：", question.Analysis, 24, 6, 9.2)
	}
	for subIndex, sub := range question.SubQuestions {
		answer := firstNonEmpty(sub.Answer, "-")
		renderer.writeLabeledMarkdown(fmt.Sprintf("小问 %d 答案：", subIndex+1), answer, 24, 6, 9.2)
		if strings.TrimSpace(sub.Analysis) != "" {
			renderer.writeLabeledMarkdown("解析：", sub.Analysis, 28, 6, 9.2)
		}
	}
	pdf.Ln(2)
	pdf.SetDrawColor(190, 190, 190)
	pdf.SetLineWidth(0.18)
	pdf.Line(18, pdf.GetY(), 192, pdf.GetY())
	pdf.Ln(3)
	resetPaperPDFColors(pdf)
}

func (renderer *paperPDFRenderer) writeMarkdown(prefix string, value string, x float64, lineHeight float64) {
	value = strings.TrimSpace(value)
	matches := paperMarkdownImagePattern.FindAllStringSubmatchIndex(value, -1)
	cursor := 0
	pendingPrefix := prefix

	writeText := func(raw string, force bool) {
		text := stripPaperText(raw)
		if text == "" && !force {
			return
		}
		renderer.pdf.SetX(x)
		renderer.pdf.MultiCell(0, lineHeight, pendingPrefix+text, "", "L", false)
		pendingPrefix = ""
	}

	for _, match := range matches {
		beforeImage := value[cursor:match[0]]
		alt := strings.TrimSpace(value[match[2]:match[3]])
		source := strings.TrimSpace(value[match[4]:match[5]])
		renderer.keepTextWithFollowingImage(pendingPrefix, beforeImage, source, x, lineHeight)
		writeText(beforeImage, pendingPrefix != "")
		if err := renderer.writeImage(source, x); err != nil {
			fallback := "图片"
			if alt != "" {
				fallback = "图片：" + stripPaperText(alt)
			}
			writeText("（"+fallback+"加载失败）", true)
		}
		cursor = match[1]
	}
	writeText(value[cursor:], pendingPrefix != "")
}

func (renderer *paperPDFRenderer) prepareImage(source string) paperPDFImage {
	item, ok := renderer.images[source]
	if ok {
		return item
	}

	data, width, height, err := loadPaperImage(source)
	item = paperPDFImage{width: width, height: height, err: err}
	if err == nil {
		sum := sha256.Sum256(data)
		item.name = fmt.Sprintf("paper-image-%x", sum[:12])
		info := renderer.pdf.RegisterImageOptionsReader(
			item.name,
			gofpdf.ImageOptions{ImageType: "PNG", ReadDpi: true},
			bytes.NewReader(data),
		)
		if info == nil {
			item.err = firstNonNil(renderer.pdf.Error(), errors.New("PDF 图片注册失败"))
		}
	}
	renderer.images[source] = item
	return item
}

func (renderer *paperPDFRenderer) paperImageSize(item paperPDFImage, x float64) (float64, float64) {
	pageWidth, pageHeight := renderer.pdf.GetPageSize()
	_, top, right, bottom := renderer.pdf.GetMargins()
	maxWidth := pageWidth - right - x
	maxHeight := math.Min(105, pageHeight-top-bottom-10)
	width := math.Max(28, float64(item.width)*0.20)
	if width > maxWidth {
		width = maxWidth
	}
	height := width * float64(item.height) / float64(item.width)
	if height > maxHeight {
		width *= maxHeight / height
		height = maxHeight
	}
	return width, height
}

func (renderer *paperPDFRenderer) keepTextWithFollowingImage(prefix string, text string, source string, x float64, lineHeight float64) {
	item := renderer.prepareImage(source)
	if item.err != nil {
		return
	}
	pageWidth, pageHeight := renderer.pdf.GetPageSize()
	_, top, right, bottom := renderer.pdf.GetMargins()
	contentWidth := pageWidth - right - x
	cleanText := prefix + stripPaperText(text)
	lineCount := 0
	for _, line := range strings.Split(cleanText, "\n") {
		lineCount += int(math.Max(1, math.Ceil(renderer.pdf.GetStringWidth(line)/contentWidth)))
	}
	_, imageHeight := renderer.paperImageSize(item, x)
	requiredHeight := float64(lineCount)*lineHeight + imageHeight + 4
	if requiredHeight < pageHeight-top-bottom && renderer.pdf.GetY()+requiredHeight > pageHeight-bottom {
		renderer.pdf.AddPage()
	}
}

func (renderer *paperPDFRenderer) writeImage(source string, x float64) error {
	item := renderer.prepareImage(source)
	if item.err != nil {
		return item.err
	}

	pageWidth, pageHeight := renderer.pdf.GetPageSize()
	_, _, right, bottom := renderer.pdf.GetMargins()
	maxWidth := pageWidth - right - x
	width, height := renderer.paperImageSize(item, x)
	if renderer.pdf.GetY()+height+4 > pageHeight-bottom {
		renderer.pdf.AddPage()
	}

	imageX := x + (maxWidth-width)/2
	renderer.pdf.ImageOptions(
		item.name,
		imageX,
		renderer.pdf.GetY()+1,
		width,
		height,
		false,
		gofpdf.ImageOptions{ImageType: "PNG", ReadDpi: true},
		0,
		"",
	)
	renderer.pdf.SetY(renderer.pdf.GetY() + height + 3)
	return renderer.pdf.Error()
}

func loadPaperImage(source string) ([]byte, int, int, error) {
	source = strings.TrimSpace(source)
	var data []byte
	var err error
	if strings.HasPrefix(strings.ToLower(source), "data:image/") {
		data, err = decodePaperDataImage(source)
	} else {
		data, err = downloadPaperImage(source)
	}
	if err != nil {
		return nil, 0, 0, err
	}
	return normalizePaperImage(data)
}

func decodePaperDataImage(source string) ([]byte, error) {
	commaIndex := strings.IndexByte(source, ',')
	if commaIndex <= 0 || !strings.Contains(strings.ToLower(source[:commaIndex]), ";base64") {
		return nil, errors.New("PDF 图片 data URI 格式不正确")
	}
	data, err := base64.StdEncoding.DecodeString(source[commaIndex+1:])
	if err != nil {
		return nil, errors.New("PDF 图片 data URI 解码失败")
	}
	if len(data) > maxPaperImageSize {
		return nil, errors.New("PDF 图片大小超过限制")
	}
	return data, nil
}

func downloadPaperImage(source string) ([]byte, error) {
	parsed, err := url.Parse(source)
	if err != nil {
		return nil, errors.New("PDF 图片地址格式不正确")
	}
	if err := validatePaperImageURL(parsed); err != nil {
		return nil, err
	}

	res, err := paperImageHTTPClient.Get(parsed.String())
	if err != nil {
		return nil, fmt.Errorf("下载 PDF 图片失败: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("下载 PDF 图片失败: HTTP %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, maxPaperImageSize+1))
	if err != nil {
		return nil, fmt.Errorf("读取 PDF 图片失败: %w", err)
	}
	if len(data) > maxPaperImageSize {
		return nil, errors.New("PDF 图片大小超过限制")
	}
	return data, nil
}

func validatePaperImageURL(parsed *url.URL) error {
	if parsed == nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return errors.New("PDF 图片仅支持 HTTP 或 HTTPS 地址")
	}
	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return errors.New("PDF 图片地址不允许访问本机")
	}
	ips, err := net.LookupIP(host)
	if err != nil {
		return fmt.Errorf("无法解析 PDF 图片地址: %w", err)
	}
	for _, ip := range ips {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
			return errors.New("PDF 图片地址不允许访问内网")
		}
	}
	return nil
}

func normalizePaperImage(data []byte) ([]byte, int, int, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return nil, 0, 0, errors.New("PDF 图片格式不受支持")
	}
	if int64(config.Width)*int64(config.Height) > maxPaperImagePixels {
		return nil, 0, 0, errors.New("PDF 图片像素尺寸超过限制")
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, 0, 0, errors.New("PDF 图片解码失败")
	}
	oriented := orientPaperImageForPDF(decoded, data)
	bounds := oriented.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	converted := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.Draw(converted, converted.Bounds(), oriented, bounds.Min, draw.Src)
	var normalized bytes.Buffer
	if err := png.Encode(&normalized, converted); err != nil {
		return nil, 0, 0, errors.New("PDF 图片转换失败")
	}
	return normalized.Bytes(), width, height, nil
}

func orientPaperImageForPDF(source image.Image, data []byte) image.Image {
	orientation := readJPEGEXIFOrientation(data)
	oriented := applyPaperImageOrientation(source, orientation)
	if orientation == 1 && paperImageLooksSideways(oriented) {
		return applyPaperImageOrientation(oriented, 8)
	}
	return oriented
}

func paperImageLooksSideways(source image.Image) bool {
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	return width > 0 && height >= 160 && height >= width*4
}

func firstNonNil(values ...error) error {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func resolvePDFFontPath() (string, error) {
	for _, candidate := range pdfFontCandidates() {
		if isGofpdfTrueTypeFont(candidate) {
			return candidate, nil
		}
	}
	return "", errors.New("未找到兼容的中文 PDF 字体，请设置 BIGO_PDF_FONT 指向 TrueType TTF 字体文件（不支持 TTC）")
}

func pdfFontCandidates() []string {
	candidates := make([]string, 0, 8)
	if envPath := strings.TrimSpace(os.Getenv("BIGO_PDF_FONT")); envPath != "" {
		candidates = append(candidates, envPath)
	}
	return append(candidates,
		`C:\Windows\Fonts\阿里巴巴普惠体 R.ttf`,
		`C:\Windows\Fonts\阿里巴巴普惠体 M.ttf`,
		`C:\Windows\Fonts\msyh.ttf`,
		`C:\Windows\Fonts\simsun.ttf`,
		"/opt/bigo/fonts/NotoSansSC.ttf",
		"/usr/share/fonts/truetype/noto/NotoSansSC-Regular.ttf",
	)
}

func resolvePDFBoldFontPath(regularFontPath string) string {
	for _, candidate := range pdfBoldFontCandidates(regularFontPath) {
		if isGofpdfTrueTypeFont(candidate) {
			return candidate
		}
	}
	return regularFontPath
}

func pdfBoldFontCandidates(regularFontPath string) []string {
	candidates := make([]string, 0, 8)
	if envPath := strings.TrimSpace(os.Getenv("BIGO_PDF_BOLD_FONT")); envPath != "" {
		candidates = append(candidates, envPath)
	}
	regularDir := filepath.Dir(regularFontPath)
	return append(candidates,
		filepath.Join(regularDir, "NotoSansSC-SemiBold.ttf"),
		filepath.Join(regularDir, "NotoSansSC-Bold.ttf"),
		`C:\Windows\Fonts\阿里巴巴普惠体 M.ttf`,
		`C:\Windows\Fonts\simhei.ttf`,
		"/opt/bigo/fonts/NotoSansSC-SemiBold.ttf",
		"/usr/share/fonts/truetype/noto/NotoSansSC-Medium.ttf",
	)
}

func isGofpdfTrueTypeFont(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	header := make([]byte, 4)
	if _, err := io.ReadFull(file, header); err != nil {
		return false
	}
	return bytes.Equal(header, []byte{0x00, 0x01, 0x00, 0x00})
}

func trueTypeEmbeddingFSType(path string) (uint16, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	header := make([]byte, 12)
	if _, err := io.ReadFull(file, header); err != nil {
		return 0, err
	}
	if !bytes.Equal(header[:4], []byte{0x00, 0x01, 0x00, 0x00}) {
		return 0, errors.New("不是 TrueType 字体")
	}
	tableCount := int(binary.BigEndian.Uint16(header[4:6]))
	if tableCount < 1 || tableCount > 512 {
		return 0, errors.New("TrueType 字体表数量无效")
	}
	records := make([]byte, tableCount*16)
	if _, err := io.ReadFull(file, records); err != nil {
		return 0, err
	}
	for index := 0; index < tableCount; index++ {
		record := records[index*16 : (index+1)*16]
		if string(record[:4]) != "OS/2" {
			continue
		}
		offset := int64(binary.BigEndian.Uint32(record[8:12]))
		length := binary.BigEndian.Uint32(record[12:16])
		if length < 10 {
			return 0, errors.New("TrueType OS/2 字体表不完整")
		}
		value := make([]byte, 2)
		if _, err := file.ReadAt(value, offset+8); err != nil {
			return 0, err
		}
		return binary.BigEndian.Uint16(value), nil
	}
	return 0, errors.New("TrueType 字体缺少 OS/2 字体表")
}

func isInstallableTrueTypeFont(path string) bool {
	fsType, err := trueTypeEmbeddingFSType(path)
	return err == nil && fsType == 0
}

func stripPaperText(value string) string {
	text := strings.TrimSpace(value)
	text = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, text)
	text = paperMarkdownImagePattern.ReplaceAllString(text, "（图片：$1）")
	text = paperMarkdownLinkPattern.ReplaceAllString(text, "$1")
	text = regexp.MustCompile("(?s)```[^\\n]*\\n?(.*?)```").ReplaceAllString(text, "$1")
	text = regexp.MustCompile(`(?m)^\s{0,3}#{1,6}\s+`).ReplaceAllString(text, "")
	text = regexp.MustCompile(`(?m)^\s{0,3}>\s?`).ReplaceAllString(text, "")
	text = regexp.MustCompile(`\*\*([^*\n]+)\*\*`).ReplaceAllString(text, "$1")
	text = regexp.MustCompile(`__([^_\n]+)__`).ReplaceAllString(text, "$1")
	text = regexp.MustCompile("`([^`\\n]+)`").ReplaceAllString(text, "$1")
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

type pdfStreamPayload struct {
	Dict []byte
	Data []byte
}

func extractPDFText(data []byte) (string, error) {
	if len(data) == 0 {
		return "", errors.New("PDF 文件为空")
	}

	streams := extractPDFStreams(data)
	segments := make([]string, 0, len(streams)*4)
	for _, stream := range streams {
		for _, content := range decodePDFStreamCandidates(stream) {
			segments = append(segments, extractPDFTextSegments(content)...)
		}
	}

	if len(segments) == 0 {
		segments = append(segments, extractPDFTextSegments(data)...)
	}

	text := cleanPDFTextSegments(segments)
	if text == "" {
		return "", errors.New("未抽取到可用文本，可能是扫描版 PDF")
	}
	return text, nil
}

func extractPDFStreams(data []byte) []pdfStreamPayload {
	streams := make([]pdfStreamPayload, 0)
	offset := 0
	for offset < len(data) {
		relativeStart := bytes.Index(data[offset:], []byte("stream"))
		if relativeStart < 0 {
			break
		}
		streamStart := offset + relativeStart
		contentStart := streamStart + len("stream")
		if contentStart < len(data) && data[contentStart] == '\r' {
			contentStart++
			if contentStart < len(data) && data[contentStart] == '\n' {
				contentStart++
			}
		} else if contentStart < len(data) && data[contentStart] == '\n' {
			contentStart++
		}

		relativeEnd := bytes.Index(data[contentStart:], []byte("endstream"))
		if relativeEnd < 0 {
			break
		}
		streamEnd := contentStart + relativeEnd
		dictStart := bytes.LastIndex(data[:streamStart], []byte("<<"))
		dict := []byte(nil)
		if dictStart >= 0 {
			dict = data[dictStart:streamStart]
		}

		streams = append(streams, pdfStreamPayload{
			Dict: dict,
			Data: bytes.TrimRight(data[contentStart:streamEnd], "\r\n"),
		})
		offset = streamEnd + len("endstream")
	}
	return streams
}

func decodePDFStreamCandidates(stream pdfStreamPayload) [][]byte {
	candidates := [][]byte{stream.Data}
	if !bytes.Contains(stream.Dict, []byte("/FlateDecode")) {
		return candidates
	}

	if decoded, err := zlibDecode(stream.Data); err == nil {
		candidates = append(candidates, decoded)
		return candidates
	}
	if decoded, err := flateDecode(stream.Data); err == nil {
		candidates = append(candidates, decoded)
	}
	return candidates
}

func zlibDecode(data []byte) ([]byte, error) {
	reader, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

func flateDecode(data []byte) ([]byte, error) {
	reader := flate.NewReader(bytes.NewReader(data))
	defer reader.Close()
	return io.ReadAll(reader)
}

func extractPDFTextSegments(data []byte) []string {
	segments := make([]string, 0)
	for index := 0; index < len(data); index++ {
		switch data[index] {
		case '(':
			value, next := readPDFLiteralString(data, index)
			if strings.TrimSpace(value) != "" {
				segments = append(segments, value)
			}
			index = next
		case '<':
			if index+1 < len(data) && data[index+1] == '<' {
				continue
			}
			value, next := readPDFHexString(data, index)
			if strings.TrimSpace(value) != "" {
				segments = append(segments, value)
			}
			index = next
		}
	}
	return segments
}

func readPDFLiteralString(data []byte, start int) (string, int) {
	var builder strings.Builder
	depth := 1
	for index := start + 1; index < len(data); index++ {
		ch := data[index]
		if ch == '\\' {
			if index+1 >= len(data) {
				return builder.String(), index
			}
			next := data[index+1]
			switch next {
			case 'n':
				builder.WriteByte('\n')
			case 'r':
				builder.WriteByte('\r')
			case 't':
				builder.WriteByte('\t')
			case 'b', 'f':
				builder.WriteByte(' ')
			case '(', ')', '\\':
				builder.WriteByte(next)
			case '\r':
				if index+2 < len(data) && data[index+2] == '\n' {
					index++
				}
			case '\n':
			default:
				if next >= '0' && next <= '7' {
					end := index + 1
					for end < len(data) && end < index+4 && data[end] >= '0' && data[end] <= '7' {
						end++
					}
					var value byte
					for _, digit := range data[index+1 : end] {
						value = value*8 + (digit - '0')
					}
					builder.WriteByte(value)
					index = end - 1
					continue
				}
				builder.WriteByte(next)
			}
			index++
			continue
		}
		if ch == '(' {
			depth++
			builder.WriteByte(ch)
			continue
		}
		if ch == ')' {
			depth--
			if depth == 0 {
				return builder.String(), index
			}
			builder.WriteByte(ch)
			continue
		}
		builder.WriteByte(ch)
	}
	return builder.String(), len(data) - 1
}

func readPDFHexString(data []byte, start int) (string, int) {
	end := start + 1
	for end < len(data) && data[end] != '>' {
		end++
	}
	if end >= len(data) {
		return "", len(data) - 1
	}

	raw := make([]byte, 0, end-start-1)
	for _, ch := range data[start+1 : end] {
		if (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F') {
			raw = append(raw, ch)
		}
	}
	if len(raw) == 0 {
		return "", end
	}
	if len(raw)%2 == 1 {
		raw = append(raw, '0')
	}

	decoded, err := hex.DecodeString(string(raw))
	if err != nil {
		return "", end
	}
	if len(decoded) >= 2 && decoded[0] == 0xfe && decoded[1] == 0xff {
		return decodeUTF16BE(decoded[2:]), end
	}
	if looksUTF16BE(decoded) {
		return decodeUTF16BE(decoded), end
	}
	return string(decoded), end
}

func looksUTF16BE(data []byte) bool {
	if len(data) < 4 || len(data)%2 != 0 {
		return false
	}
	zeroHighBytes := 0
	for index := 0; index < len(data); index += 2 {
		if data[index] == 0 {
			zeroHighBytes++
		}
	}
	return zeroHighBytes*2 >= len(data)/2
}

func decodeUTF16BE(data []byte) string {
	values := make([]uint16, 0, len(data)/2)
	for index := 0; index+1 < len(data); index += 2 {
		values = append(values, uint16(data[index])<<8|uint16(data[index+1]))
	}
	return string(utf16.Decode(values))
}

func cleanPDFTextSegments(segments []string) string {
	cleaned := make([]string, 0, len(segments))
	for _, segment := range segments {
		text := strings.TrimSpace(strings.Map(func(r rune) rune {
			if r == '\n' || r == '\r' || r == '\t' {
				return ' '
			}
			if r < 32 {
				return -1
			}
			return r
		}, segment))
		text = strings.Join(strings.Fields(text), " ")
		if text != "" {
			cleaned = append(cleaned, text)
		}
	}
	return strings.Join(uniqueStrings(cleaned), "\n")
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

		paragraphs := regexp.MustCompile(`(?s)<w:p\b.*?</w:p>`).FindAll(xmlData, -1)
		if len(paragraphs) == 0 {
			return "", errors.New("docx 文本为空")
		}

		segments := make([]string, 0, len(paragraphs))
		textPattern := regexp.MustCompile(`(?s)<w:t[^>]*>(.*?)</w:t>`)
		for _, paragraph := range paragraphs {
			matches := textPattern.FindAllSubmatch(paragraph, -1)
			if len(matches) == 0 {
				continue
			}
			var builder strings.Builder
			for _, match := range matches {
				if len(match) < 2 {
					continue
				}
				builder.WriteString(html.UnescapeString(string(match[1])))
			}
			text := strings.TrimSpace(builder.String())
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
