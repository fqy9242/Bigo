package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

type PaperGradeHistoryFilter struct {
	SourceType string
	SourceID   int64
	BankID     int64
	PaperID    int64
	Page       int
	PageSize   int
}

type PaperGradeHistoryService struct{}

var DefaultPaperGradeHistoryService = &PaperGradeHistoryService{}

func (s *PaperGradeHistoryService) List(
	userID int64,
	filter PaperGradeHistoryFilter,
) (*dto.PaperGradeHistoryPageVO, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 50 {
		pageSize = 50
	}

	query := repository.DB.Model(&model.PaperGrade{}).
		Joins("JOIN paper_exam ON paper_exam.id = paper_grade.paper_id AND paper_exam.deleted_at IS NULL").
		Where("paper_grade.user_id = ?", userID)
	if sourceType := strings.TrimSpace(filter.SourceType); sourceType != "" {
		if sourceType != paperSourceBank && sourceType != paperSourceWrongBook {
			return nil, errors.New("试卷来源类型无效")
		}
		query = query.Where("paper_exam.source_type = ?", sourceType)
	}
	if filter.SourceID > 0 {
		query = query.Where("paper_exam.source_id = ?", filter.SourceID)
	}
	if filter.BankID > 0 {
		query = query.Where("paper_grade.bank_id = ?", filter.BankID)
	}
	if filter.PaperID > 0 {
		query = query.Where("paper_grade.paper_id = ?", filter.PaperID)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var grades []model.PaperGrade
	if err := query.
		Select("paper_grade.*").
		Order("paper_grade.created_at DESC, paper_grade.id DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Find(&grades).Error; err != nil {
		return nil, err
	}

	papers, err := paperGradePaperMap(userID, grades)
	if err != nil {
		return nil, err
	}
	imageCounts, err := paperGradeImageCounts(userID, grades)
	if err != nil {
		return nil, err
	}
	items := make([]dto.PaperGradeRecordVO, 0, len(grades))
	for _, grade := range grades {
		paper, ok := papers[grade.PaperID]
		if !ok {
			continue
		}
		var result dto.PaperGradeResultVO
		_ = json.Unmarshal([]byte(grade.ResultJSON), &result)
		items = append(items, dto.PaperGradeRecordVO{
			GradeID:       grade.ID,
			PaperID:       grade.PaperID,
			PaperCode:     paper.PaperCode,
			PaperTitle:    paper.Title,
			BankID:        grade.BankID,
			SourceType:    paper.SourceType,
			SourceID:      paper.SourceID,
			EarnedScore:   roundPaperScore(grade.EarnedScore),
			TotalScore:    roundPaperScore(grade.TotalScore),
			Percentage:    roundPaperScore(grade.Percentage),
			Summary:       grade.Summary,
			ImageCount:    imageCounts[grade.ID],
			QuestionCount: len(result.Items),
			GradedAt:      grade.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &dto.PaperGradeHistoryPageVO{
		List:     items,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (s *PaperGradeHistoryService) Detail(userID, gradeID int64) (*dto.PaperGradeDetailVO, error) {
	grade, paper, err := ownedPaperGrade(userID, gradeID)
	if err != nil {
		return nil, err
	}
	var result dto.PaperGradeResultVO
	if err := json.Unmarshal([]byte(grade.ResultJSON), &result); err != nil {
		return nil, errors.New("阅卷结果数据损坏")
	}
	normalizeStoredObjectivePaperFeedback(result.Items)
	result.GradeID = grade.ID
	result.PaperID = grade.PaperID
	result.PaperCode = paper.PaperCode
	result.EarnedScore = roundPaperScore(grade.EarnedScore)
	result.TotalScore = roundPaperScore(grade.TotalScore)
	result.Percentage = roundPaperScore(grade.Percentage)
	result.Summary = grade.Summary
	result.GradedAt = grade.CreatedAt.Format("2006-01-02 15:04:05")
	if strings.TrimSpace(result.ScoringMode) == "" {
		if paper.HasConfiguredScores {
			result.ScoringMode = "configured"
		} else {
			result.ScoringMode = "percentage"
		}
	}
	result.HasConfiguredScores = paper.HasConfiguredScores

	var images []model.PaperGradeImage
	if err := repository.DB.
		Where("grade_id = ? AND user_id = ?", grade.ID, userID).
		Order("page_index ASC, id ASC").
		Find(&images).Error; err != nil {
		return nil, err
	}
	imageItems := make([]dto.PaperGradeImageVO, 0, len(images))
	for _, image := range images {
		imageItems = append(imageItems, paperGradeImageVO(image))
	}
	return &dto.PaperGradeDetailVO{
		PaperGradeResultVO: result,
		PaperTitle:         paper.Title,
		BankID:             grade.BankID,
		SourceType:         paper.SourceType,
		SourceID:           paper.SourceID,
		Images:             imageItems,
	}, nil
}

func (s *PaperGradeHistoryService) OpenImage(
	userID, gradeID, imageID int64,
) (*model.PaperGradeImage, io.ReadCloser, error) {
	if _, _, err := ownedPaperGrade(userID, gradeID); err != nil {
		return nil, nil, err
	}
	var image model.PaperGradeImage
	if err := repository.DB.
		Where("id = ? AND grade_id = ? AND user_id = ?", imageID, gradeID, userID).
		First(&image).Error; err != nil {
		return nil, nil, errors.New("答卷图片不存在或无权限")
	}
	body, err := DefaultStorageService.OpenPrivateFile(image.ObjectKey)
	if err != nil {
		return nil, nil, err
	}
	return &image, body, nil
}

func (s *PaperGradeHistoryService) Regrade(
	ctx context.Context,
	userID, gradeID int64,
	confirmExternalAI bool,
) (*dto.PaperGradeResultVO, error) {
	if !confirmExternalAI {
		return nil, errors.New("请先确认允许将已保存的答卷图片发送到当前配置的外部 AI 服务")
	}
	grade, paper, err := ownedPaperGrade(userID, gradeID)
	if err != nil {
		return nil, err
	}
	var images []model.PaperGradeImage
	if err := repository.DB.
		Where("grade_id = ? AND user_id = ?", gradeID, userID).
		Order("page_index ASC, id ASC").
		Find(&images).Error; err != nil {
		return nil, err
	}
	if len(images) == 0 {
		return nil, errors.New("该阅卷记录没有保存原答卷，请重新上传答卷图片")
	}

	startedAt := time.Now()
	imageParts, enhancedImageParts, answerUploads, err := readStoredPaperAnswerImages(images)
	if err != nil {
		return nil, err
	}
	preparedAt := time.Now()

	switch paper.SourceType {
	case paperSourceBank:
		bank, err := DefaultBankService.ensureBankReadable(userID, paper.BankID)
		if err != nil {
			return nil, err
		}
		rules, subjectName, err := loadGradingRulesForBank(bank)
		if err != nil {
			return nil, err
		}
		return gradePreparedPaperImages(
			ctx, userID, paper.BankID, *paper, rules, subjectName, bank.Name,
			imageParts, enhancedImageParts, answerUploads, startedAt, preparedAt,
		)
	case paperSourceWrongBook:
		book, err := DefaultWrongBookService.ensureBookOwner(userID, paper.SourceID)
		if err != nil {
			return nil, err
		}
		rules, err := loadGradingRulesForOwner(userID)
		if err != nil {
			return nil, err
		}
		result, err := gradePreparedPaperImages(
			ctx, userID, 0, *paper, rules, book.Name, book.Name,
			imageParts, enhancedImageParts, answerUploads, startedAt, preparedAt,
		)
		if err != nil {
			return nil, err
		}
		changedItems := changedReliablePaperGradeItems(grade.ResultJSON, result.Items)
		if len(changedItems) > 0 {
			if err := DefaultWrongBookService.applyPaperGradeToReviewSchedule(*book, changedItems); err != nil {
				return nil, err
			}
		}
		return result, nil
	default:
		return nil, errors.New("不支持的试卷来源")
	}
}

func readStoredPaperAnswerImages(
	images []model.PaperGradeImage,
) ([]aiImportFilePart, []aiImportFilePart, []paperAnswerUpload, error) {
	return readStoredPaperAnswerImagesWithOpener(images, DefaultStorageService.OpenPrivateFile)
}

func readStoredPaperAnswerImagesWithOpener(
	images []model.PaperGradeImage,
	openFile func(string) (io.ReadCloser, error),
) ([]aiImportFilePart, []aiImportFilePart, []paperAnswerUpload, error) {
	if len(images) > 8 {
		return nil, nil, nil, errors.New("原答卷超过 8 页，请重新上传需要阅卷的页面")
	}
	parts := make([]aiImportFilePart, 0, len(images))
	enhancedParts := make([]aiImportFilePart, 0, len(images))
	uploads := make([]paperAnswerUpload, 0, len(images))
	for index, image := range images {
		body, err := openFile(image.ObjectKey)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("读取原答卷第 %d 页失败: %w", image.PageIndex, err)
		}
		data, readErr := io.ReadAll(io.LimitReader(body, maxAIImportFileSize+1))
		closeErr := body.Close()
		if readErr != nil {
			return nil, nil, nil, fmt.Errorf("读取原答卷第 %d 页失败: %w", image.PageIndex, readErr)
		}
		if closeErr != nil {
			return nil, nil, nil, closeErr
		}
		if len(data) == 0 {
			return nil, nil, nil, fmt.Errorf("原答卷第 %d 页为空", image.PageIndex)
		}
		if int64(len(data)) > maxAIImportFileSize {
			return nil, nil, nil, fmt.Errorf("原答卷第 %d 页超过 8MB，请重新上传", image.PageIndex)
		}
		contentType := strings.TrimSpace(image.ContentType)
		if !strings.HasPrefix(contentType, "image/") {
			contentType = http.DetectContentType(data)
		}
		if !strings.HasPrefix(contentType, "image/") {
			return nil, nil, nil, fmt.Errorf("原答卷第 %d 页不是支持的图片文件", image.PageIndex)
		}
		filename, filenameErr := normalizeLearningDriveFilename(image.OriginalName)
		if filenameErr != nil {
			filename = fmt.Sprintf("answer-page-%d", index+1)
		}
		pageIndex := image.PageIndex
		if pageIndex < 1 {
			pageIndex = index + 1
		}
		original, enhanced := buildPaperAnswerImageParts(filename, contentType, data)
		parts = append(parts, original)
		enhancedParts = append(enhancedParts, enhanced)
		uploads = append(uploads, paperAnswerUpload{
			Filename:    filename,
			ContentType: contentType,
			Data:        data,
			PageIndex:   pageIndex,
		})
	}
	return parts, enhancedParts, uploads, nil
}

func changedReliablePaperGradeItems(
	previousResultJSON string,
	nextItems []dto.PaperGradeQuestionVO,
) []dto.PaperGradeQuestionVO {
	var previous dto.PaperGradeResultVO
	_ = json.Unmarshal([]byte(previousResultJSON), &previous)
	previousByQuestionID := make(map[int64]dto.PaperGradeQuestionVO, len(previous.Items))
	for _, item := range previous.Items {
		previousByQuestionID[item.QuestionID] = item
	}
	changed := make([]dto.PaperGradeQuestionVO, 0, len(nextItems))
	for _, item := range nextItems {
		if !paperGradeUpdatesWrongBookReview(item) {
			continue
		}
		old, exists := previousByQuestionID[item.QuestionID]
		if !exists || !paperGradeUpdatesWrongBookReview(old) || old.Correct != item.Correct {
			changed = append(changed, item)
		}
	}
	return changed
}

func (s *PaperGradeHistoryService) DeleteForPapers(userID int64, paperIDs []int64) error {
	if len(paperIDs) == 0 {
		return nil
	}
	var grades []model.PaperGrade
	if err := repository.DB.
		Where("user_id = ? AND paper_id IN ?", userID, paperIDs).
		Find(&grades).Error; err != nil {
		return err
	}
	gradeIDs := make([]int64, 0, len(grades))
	for _, grade := range grades {
		gradeIDs = append(gradeIDs, grade.ID)
	}
	if len(gradeIDs) == 0 {
		return nil
	}
	var images []model.PaperGradeImage
	if err := repository.DB.
		Where("user_id = ? AND grade_id IN ?", userID, gradeIDs).
		Find(&images).Error; err != nil {
		return err
	}
	for _, image := range images {
		if err := DefaultStorageService.DeletePrivateFile(image.ObjectKey); err != nil {
			return err
		}
	}
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Where("grade_id IN ?", gradeIDs).
			Delete(&model.PaperGradeImage{}).Error; err != nil {
			return err
		}
		return tx.Unscoped().Where("id IN ? AND user_id = ?", gradeIDs, userID).
			Delete(&model.PaperGrade{}).Error
	})
}

func (s *PaperGradeHistoryService) Delete(userID, gradeID int64) error {
	grade, _, err := ownedPaperGrade(userID, gradeID)
	if err != nil {
		return err
	}
	var images []model.PaperGradeImage
	if err := repository.DB.
		Where("grade_id = ? AND user_id = ?", grade.ID, userID).
		Find(&images).Error; err != nil {
		return err
	}
	for _, image := range images {
		if err := DefaultStorageService.DeletePrivateFile(image.ObjectKey); err != nil {
			return err
		}
	}
	return repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("grade_id = ? AND user_id = ?", grade.ID, userID).
			Delete(&model.PaperGradeImage{}).Error; err != nil {
			return err
		}
		return tx.Delete(grade).Error
	})
}

func ownedPaperGrade(userID, gradeID int64) (*model.PaperGrade, *model.PaperExam, error) {
	var grade model.PaperGrade
	if err := repository.DB.Where("id = ? AND user_id = ?", gradeID, userID).First(&grade).Error; err != nil {
		return nil, nil, errors.New("阅卷记录不存在或无权限")
	}
	var paper model.PaperExam
	if err := repository.DB.Where("id = ? AND user_id = ?", grade.PaperID, userID).First(&paper).Error; err != nil {
		return nil, nil, errors.New("对应试卷不存在或无权限")
	}
	return &grade, &paper, nil
}

func paperGradePaperMap(userID int64, grades []model.PaperGrade) (map[int64]model.PaperExam, error) {
	ids := make([]int64, 0, len(grades))
	for _, grade := range grades {
		ids = append(ids, grade.PaperID)
	}
	result := make(map[int64]model.PaperExam, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var papers []model.PaperExam
	if err := repository.DB.Where("id IN ? AND user_id = ?", ids, userID).Find(&papers).Error; err != nil {
		return nil, err
	}
	for _, paper := range papers {
		result[paper.ID] = paper
	}
	return result, nil
}

func paperGradeImageCounts(userID int64, grades []model.PaperGrade) (map[int64]int, error) {
	ids := make([]int64, 0, len(grades))
	for _, grade := range grades {
		ids = append(ids, grade.ID)
	}
	result := make(map[int64]int, len(ids))
	if len(ids) == 0 {
		return result, nil
	}
	var rows []struct {
		GradeID int64
		Count   int
	}
	if err := repository.DB.Model(&model.PaperGradeImage{}).
		Select("grade_id, COUNT(*) AS count").
		Where("user_id = ? AND grade_id IN ?", userID, ids).
		Group("grade_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.GradeID] = row.Count
	}
	return result, nil
}

func paperGradeImageVO(image model.PaperGradeImage) dto.PaperGradeImageVO {
	return dto.PaperGradeImageVO{
		ID:           image.ID,
		PageIndex:    image.PageIndex,
		OriginalName: image.OriginalName,
		ContentType:  image.ContentType,
		SizeBytes:    image.SizeBytes,
	}
}
