package service

import (
	"context"
	"errors"
	"mime/multipart"
	"strings"
	"time"

	"gorm.io/gorm"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

type PaperListFilter struct {
	Keyword    string
	SourceType string
	Status     string
	Page       int
	PageSize   int
}

type PaperManagementService struct{}

var DefaultPaperManagementService = &PaperManagementService{}

func (s *PaperManagementService) List(
	userID int64,
	filter PaperListFilter,
) (*dto.PaperExamPageVO, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	query, err := paperListQuery(userID, filter)
	if err != nil {
		return nil, err
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var papers []model.PaperExam
	if err := query.
		Order("paper_exam.created_at DESC, paper_exam.id DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Find(&papers).Error; err != nil {
		return nil, err
	}
	items, err := buildPaperExamVOs(userID, papers)
	if err != nil {
		return nil, err
	}

	var allCount int64
	if err := repository.DB.Model(&model.PaperExam{}).
		Where("user_id = ?", userID).
		Count(&allCount).Error; err != nil {
		return nil, err
	}
	gradedPaperIDs := repository.DB.Model(&model.PaperGrade{}).
		Select("paper_id").
		Where("user_id = ?", userID)
	var gradedCount int64
	if err := repository.DB.Model(&model.PaperExam{}).
		Where("user_id = ?", userID).
		Where("id IN (?)", gradedPaperIDs).
		Count(&gradedCount).Error; err != nil {
		return nil, err
	}

	return &dto.PaperExamPageVO{
		List:         items,
		Total:        total,
		PendingCount: allCount - gradedCount,
		GradedCount:  gradedCount,
		Page:         page,
		PageSize:     pageSize,
	}, nil
}

func paperListQuery(userID int64, filter PaperListFilter) (*gorm.DB, error) {
	query := repository.DB.Model(&model.PaperExam{}).Where("user_id = ?", userID)
	sourceType := strings.TrimSpace(filter.SourceType)
	if sourceType != "" && sourceType != "all" {
		if sourceType != paperSourceBank && sourceType != paperSourceWrongBook {
			return nil, errors.New("试卷来源类型无效")
		}
		query = query.Where("source_type = ?", sourceType)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("title LIKE ? OR paper_code LIKE ?", like, strings.ToUpper(like))
	}
	gradedPaperIDs := repository.DB.Model(&model.PaperGrade{}).
		Select("paper_id").
		Where("user_id = ?", userID)
	switch strings.TrimSpace(filter.Status) {
	case "", "all":
	case "pending":
		query = query.Where("id NOT IN (?)", gradedPaperIDs)
	case "graded":
		query = query.Where("id IN (?)", gradedPaperIDs)
	default:
		return nil, errors.New("试卷状态无效")
	}
	return query, nil
}

func (s *PaperManagementService) Detail(userID, paperID int64) (*dto.PaperLocatorVO, error) {
	paper, err := ownedPaperExam(userID, paperID)
	if err != nil {
		return nil, err
	}
	items, err := buildPaperExamVOs(userID, []model.PaperExam{*paper})
	if err != nil {
		return nil, err
	}
	if len(items) != 1 {
		return nil, errors.New("试卷记录异常")
	}
	return &dto.PaperLocatorVO{
		Paper:      items[0],
		BankID:     paper.BankID,
		SourceType: paper.SourceType,
		SourceID:   paper.SourceID,
	}, nil
}

func (s *PaperManagementService) Download(userID, paperID int64) ([]byte, string, error) {
	paper, err := ownedPaperExam(userID, paperID)
	if err != nil {
		return nil, "", err
	}
	questions, scores, totalScore, hasConfiguredScores, err := decodePaperExam(*paper)
	if err != nil {
		return nil, "", err
	}
	data, err := buildPaperPDF(paper.Title, "", paperQuestionsInRenderOrder(questions), paperBuildOptions{
		IncludeAnswerSheet:  true,
		PaperCode:           paper.PaperCode,
		QuestionScores:      scores,
		TotalScore:          totalScore,
		HasConfiguredScores: hasConfiguredScores,
	})
	if err != nil {
		return nil, "", err
	}
	return data, paperExportFilename(paper.Title, paper.PaperCode, time.Now()), nil
}

func (s *PaperManagementService) Delete(userID, paperID int64) error {
	paper, err := ownedPaperExam(userID, paperID)
	if err != nil {
		return err
	}
	if err := DefaultPaperGradeHistoryService.DeleteForPapers(userID, []int64{paper.ID}); err != nil {
		return err
	}
	return repository.DB.Delete(paper).Error
}

func (s *PaperManagementService) Grade(
	ctx context.Context,
	userID, paperID int64,
	confirmExternalAI bool,
	imageHeaders []*multipart.FileHeader,
) (*dto.PaperGradeResultVO, error) {
	paper, err := ownedPaperExam(userID, paperID)
	if err != nil {
		return nil, err
	}
	switch paper.SourceType {
	case paperSourceWrongBook:
		return DefaultWrongBookService.GradePaperImages(
			ctx,
			userID,
			paper.SourceID,
			paper.ID,
			confirmExternalAI,
			imageHeaders,
		)
	case paperSourceBank:
		return DefaultBankService.GradePaperImages(
			ctx,
			userID,
			paper.BankID,
			paper.ID,
			confirmExternalAI,
			imageHeaders,
		)
	default:
		return nil, errors.New("不支持的试卷来源")
	}
}

func ownedPaperExam(userID, paperID int64) (*model.PaperExam, error) {
	var paper model.PaperExam
	if err := repository.DB.
		Where("id = ? AND user_id = ?", paperID, userID).
		First(&paper).Error; err != nil {
		return nil, errors.New("试卷不存在或无权限")
	}
	return &paper, nil
}
