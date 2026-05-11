package service

import (
	"errors"
	"mime/multipart"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

type BankService struct{}

var DefaultBankService = &BankService{}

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
	for _, b := range banks {
		results = append(results, dto.BankVO{
			ID:           b.ID,
			Name:         b.Name,
			Description:  b.Description,
			CoverURL:     b.CoverURL,
			Progress:     b.Progress,
			StudiedCount: b.StudiedCount,
			TotalCount:   b.TotalCount,
			Favorite:     b.Favorite,
			NeedReview:   b.NeedReview,
			UpdatedAt:    b.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return results, nil
}

func (s *BankService) CreateBank(userID int64, req dto.CreateBankRequest) (*dto.BankVO, error) {
	bank := model.QuestionBank{
		OwnerUserID: userID,
		Name:        req.Name,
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
		Description: bank.Description,
		CoverURL:    bank.CoverURL,
		Tags:        req.Tags,
	}, nil
}

func (s *BankService) GetBankDetail(userID int64, bankID int64) (*dto.BankDetailVO, error) {
	var bank model.QuestionBank
	if err := repository.DB.Where("id = ? AND owner_user_id = ?", bankID, userID).First(&bank).Error; err != nil {
		return nil, errors.New("题库不存在或无权限")
	}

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
			Chapter:   item.QuestionChapter,
			Options:   item.QuestionOptionsJSON,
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
	item := model.QuestionItem{
		BankID:              bankID,
		QuestionTitle:       req.Title,
		QuestionType:        req.Type,
		QuestionChapter:     req.Chapter,
		QuestionOptionsJSON: req.Options,
		QuestionAnalysis:    req.Analysis,
		CorrectAnswer:       req.Answer,
	}

	if err := repository.DB.Create(&item).Error; err != nil {
		return nil, err
	}

	return &dto.BankQuestionVO{
		ID:       item.ID,
		Title:    item.QuestionTitle,
		Type:     item.QuestionType,
		Chapter:  item.QuestionChapter,
		Options:  item.QuestionOptionsJSON,
		Analysis: item.QuestionAnalysis,
		Answer:   item.CorrectAnswer,
	}, nil
}

func (s *BankService) ImportQuestions(userID int64, bankID int64, file *multipart.FileHeader) (*dto.QuestionImportResultVO, error) {
	// 留空，后续引入 Excel 解析
	return &dto.QuestionImportResultVO{SuccessCount: 0, FailCount: 0}, nil
}

func (s *BankService) SubmitQuestion(userID int64, bankID int64, questionID int64, req dto.SubmitQuestionRequest) (*dto.SubmitQuestionResultVO, error) {
	var item model.QuestionItem
	if err := repository.DB.Where("id = ? AND bank_id = ?", questionID, bankID).First(&item).Error; err != nil {
		return nil, errors.New("题目不存在")
	}

	correct := item.CorrectAnswer == req.UserAnswer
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
