package service

import (
	"context"
	"errors"
	"mime/multipart"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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
	_, err := s.deleteOwnedPapers(userID, &paperID)
	return err
}

func (s *PaperManagementService) DeleteAll(userID int64) (*dto.BulkDeleteResultVO, error) {
	count, err := s.deleteOwnedPapers(userID, nil)
	if err != nil {
		return nil, err
	}
	return &dto.BulkDeleteResultVO{DeletedCount: count}, nil
}

func (s *PaperManagementService) deleteOwnedPapers(userID int64, paperID *int64) (int64, error) {
	if userID <= 0 {
		return 0, errors.New("请先登录")
	}
	var count int64
	err := repository.DB.Transaction(func(tx *gorm.DB) error {
		query := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("user_id = ?", userID)
		if paperID != nil {
			query = query.Where("id = ?", *paperID)
		}
		var papers []model.PaperExam
		if err := query.Order("id").Find(&papers).Error; err != nil {
			return err
		}
		if len(papers) == 0 {
			if paperID != nil {
				return errors.New("试卷不存在或无权限")
			}
			return nil
		}
		ids := make([]int64, 0, len(papers))
		for _, paper := range papers {
			ids = append(ids, paper.ID)
		}
		var active int64
		if err := tx.Model(&model.PaperGradeTask{}).Where("user_id = ? AND paper_id IN ? AND status IN ?", userID, ids, []string{gradeTaskQueued, gradeTaskRunning}).Count(&active).Error; err != nil {
			return err
		}
		if active > 0 {
			return errors.New("有试卷正在后台阅卷，请完成后再删除")
		}
		// Tombstone all related records in one transaction. Private objects remain
		// retained for recovery; their API access checks require a live parent paper.
		gradeIDs := tx.Unscoped().Model(&model.PaperGrade{}).Select("id").Where("user_id = ? AND paper_id IN ?", userID, ids)
		if err := tx.Where("user_id = ? AND grade_id IN (?)", userID, gradeIDs).Delete(&model.PaperGradeImage{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ? AND paper_id IN ?", userID, ids).Delete(&model.PaperGradeTask{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ? AND paper_id IN ?", userID, ids).Delete(&model.PaperGrade{}).Error; err != nil {
			return err
		}
		result := tx.Where("user_id = ? AND id IN ?", userID, ids).Delete(&model.PaperExam{})
		count = result.RowsAffected
		return result.Error
	})
	return count, err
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
