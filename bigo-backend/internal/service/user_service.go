package service

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

type UserService struct{}

var DefaultUserService = &UserService{}

func (s *UserService) GetHomeStats(userID int64) (*dto.HomeStatsVO, error) {
	var latestDaily model.UserStudyDaily
	err := repository.DB.Where("user_id = ?", userID).Order("study_date desc").First(&latestDaily).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	var recentBank model.QuestionBank
	err = repository.DB.Where("owner_user_id = ?", userID).Order("updated_at desc").First(&recentBank).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	var recentBankVO *dto.HomeStatsRecentBankVO
	if recentBank.ID != 0 {
		recentBankVO = &dto.HomeStatsRecentBankVO{
			ID:           recentBank.ID,
			Name:         recentBank.Name,
			Progress:     recentBank.Progress,
			CorrectCount: recentBank.StudiedCount,
			TotalCount:   recentBank.TotalCount,
		}
	}

	return &dto.HomeStatsVO{
		DefeatRate:      latestDaily.DefeatRate,
		QuestionsToday:  latestDaily.QuestionsCount,
		StudyHoursToday: latestDaily.StudyHours,
		RecentBank:      recentBankVO,
	}, nil
}

func (s *UserService) GetProfile(userID int64) (*dto.ProfileVO, error) {
	var user model.UserAccount
	if err := repository.DB.First(&user, userID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	var badges []model.UserBadge
	repository.DB.Where("user_id = ?", userID).Order("display_order asc").Find(&badges)

	var badgeVOs []dto.UserBadgeVO
	for _, b := range badges {
		badgeVOs = append(badgeVOs, dto.UserBadgeVO{
			ID:    b.ID,
			Icon:  b.Icon,
			Name:  b.Name,
			Color: b.Color,
		})
	}

	return &dto.ProfileVO{
		UserID:         user.ID,
		Name:           user.Nickname,
		AvatarURL:      user.AvatarURL,
		Level:          user.LevelNum,
		StudyDays:      user.StudyDays,
		Points:         user.Points,
		Title:          user.Title,
		Badges:         badgeVOs,
		TotalQuestions: user.TotalQuestions,
		AccuracyRate:   user.AccuracyRate,
		WeeklyGrowth:   user.WeeklyGrowth,
	}, nil
}

func (s *UserService) GetStatsAnalysis(userID int64) (*dto.StatsAnalysisVO, error) {
	var user model.UserAccount
	if err := repository.DB.First(&user, userID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	// 简单实现
	var recommendBank model.QuestionBank
	repository.DB.Where("owner_user_id = ?", userID).Order("updated_at desc").First(&recommendBank)

	remainQuestions := 0
	if recommendBank.ID != 0 {
		remainQuestions = recommendBank.TotalCount - recommendBank.StudiedCount
		if remainQuestions < 0 {
			remainQuestions = 0
		}
	}

	var recommendDesc string
	var actionUrl string
	if recommendBank.ID != 0 {
		if remainQuestions > 0 {
			recommendDesc = fmt.Sprintf("你在该方向还有 %d 题待完成，建议优先巩固", remainQuestions)
		} else {
			recommendDesc = "当前题库已完成，建议复盘错题并进入下一阶段训练"
		}
		actionUrl = fmt.Sprintf("/bank_detail/%d", recommendBank.ID)
	} else {
		recommendDesc = "先创建一个题库并开始首轮练习，系统会自动生成更准确建议"
		actionUrl = "/banks"
	}

	return &dto.StatsAnalysisVO{
		TotalQuestions:        user.TotalQuestions,
		WeeklyIncreasePercent: user.WeeklyGrowth,
		AccuracyRate:          user.AccuracyRate,
		TotalHours:            0,
		FocusLevel:            fmt.Sprintf("Lv.%d 资深学者", user.LevelNum),
		RadarChart: []dto.StatsRadarItemVO{
			{Subject: "单选题", Score: 80},
			{Subject: "多选题", Score: 70},
			{Subject: "判断题", Score: 90},
		},
		AnalysisTags: []dto.StatsAnalysisTagVO{
			{Tag: "✨ 当前正确率表现稳定，继续保持", Type: "positive"},
		},
		AiRecommendation: dto.StatsAiRecommendationVO{
			Title:     "综合能力专项提升",
			Desc:      recommendDesc,
			ActionUrl: actionUrl,
		},
	}, nil
}
