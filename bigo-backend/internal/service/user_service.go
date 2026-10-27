package service

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

type UserService struct{}

var DefaultUserService = &UserService{}
var userStudyLocation = time.FixedZone("Asia/Shanghai", 8*60*60)

type statsQuestionAggregate struct {
	Completed int64
	Correct   int64
}

type statsQuestionTypeAggregate struct {
	QuestionType string
	Completed    int64
	Correct      int64
}

func (s *UserService) GetHomeStats(userID int64) (*dto.HomeStatsVO, error) {
	var todaySummary struct {
		DefeatRate     float64
		QuestionsCount int
		StudySeconds   int
	}
	studyDate := studyDateFor(time.Now())
	if err := repository.DB.Model(&model.UserStudyDaily{}).
		Where("user_id = ? AND study_date = ?", userID, studyDate.Format("2006-01-02")).
		Select(`
			COALESCE(MAX(defeat_rate), 0) AS defeat_rate,
			COALESCE(SUM(questions_count), 0) AS questions_count,
			COALESCE(SUM(CASE WHEN study_seconds > 0 THEN study_seconds ELSE ROUND(study_hours * 3600) END), 0) AS study_seconds
		`).
		Scan(&todaySummary).Error; err != nil {
		return nil, err
	}

	recentBank, err := s.findRecentLearningBank(userID)
	if err != nil {
		return nil, err
	}

	var recentBankVO *dto.HomeStatsRecentBankVO
	if recentBank != nil {
		progressStats := DefaultBankService.getUserBankProgressStats(userID, recentBank.ID)
		studiedCount, progress := bankProgressForUser(userID, *recentBank, progressStats)
		recentBankVO = &dto.HomeStatsRecentBankVO{
			ID:           recentBank.ID,
			Name:         recentBank.Name,
			Progress:     progress,
			CorrectCount: studiedCount,
			TotalCount:   recentBank.TotalCount,
		}
	}

	return &dto.HomeStatsVO{
		DefeatRate:        todaySummary.DefeatRate,
		QuestionsToday:    todaySummary.QuestionsCount,
		StudyHoursToday:   float64(todaySummary.StudySeconds) / 3600,
		StudySecondsToday: todaySummary.StudySeconds,
		RecentBank:        recentBankVO,
	}, nil
}

func normalizeStudyTimeDuration(seconds int) int {
	if seconds <= 0 {
		return 0
	}
	if seconds > 120 {
		return 120
	}
	return seconds
}

func capStudyTimeDuration(durationSeconds int, now time.Time, lastHeartbeat *time.Time) int {
	durationSeconds = normalizeStudyTimeDuration(durationSeconds)
	if durationSeconds == 0 || lastHeartbeat == nil || lastHeartbeat.IsZero() {
		return durationSeconds
	}
	elapsedSeconds := int(math.Round(now.Sub(*lastHeartbeat).Seconds()))
	if elapsedSeconds <= 0 {
		return 0
	}
	if elapsedSeconds < durationSeconds {
		return elapsedSeconds
	}
	return durationSeconds
}

func studyDateFor(value time.Time) time.Time {
	local := value.In(userStudyLocation)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, userStudyLocation)
}

func studySecondsForDaily(daily model.UserStudyDaily) int {
	if daily.StudySeconds > 0 {
		return daily.StudySeconds
	}
	legacySeconds := int(math.Round(daily.StudyHours * 3600))
	if legacySeconds < 0 {
		return 0
	}
	return legacySeconds
}

func (s *UserService) RecordStudyTime(userID int64, durationSeconds int) (*dto.StudyTimeVO, error) {
	durationSeconds = normalizeStudyTimeDuration(durationSeconds)
	if userID <= 0 || durationSeconds == 0 {
		return nil, errors.New("学习时长参数错误")
	}

	now := time.Now().In(userStudyLocation)
	studyDate := studyDateFor(now)
	var daily model.UserStudyDaily
	if err := repository.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND study_date = ?", userID, studyDate.Format("2006-01-02")).
			First(&daily).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			daily = model.UserStudyDaily{
				UserID:           userID,
				StudyDate:        studyDate,
				StudySeconds:     durationSeconds,
				StudyHeartbeatAt: &now,
			}
			return tx.Create(&daily).Error
		}
		if err != nil {
			return err
		}

		recordedSeconds := capStudyTimeDuration(durationSeconds, now, daily.StudyHeartbeatAt)
		if recordedSeconds == 0 {
			return nil
		}
		if err := tx.Model(&model.UserStudyDaily{}).
			Where("id = ?", daily.ID).
			Updates(map[string]interface{}{
				"study_seconds": gorm.Expr(
					"CASE WHEN study_seconds = 0 AND study_hours > 0 THEN ROUND(study_hours * 3600) + ? ELSE study_seconds + ? END",
					recordedSeconds,
					recordedSeconds,
				),
				"study_heartbeat_at": now,
			}).Error; err != nil {
			return err
		}
		return tx.First(&daily, daily.ID).Error
	}); err != nil {
		return nil, err
	}

	var studyDays int64
	if err := repository.DB.Model(&model.UserStudyDaily{}).
		Where("user_id = ? AND (questions_count > 0 OR study_seconds > 0 OR study_hours > 0)", userID).
		Distinct("study_date").
		Count(&studyDays).Error; err != nil {
		return nil, err
	}
	if err := repository.DB.Model(&model.UserAccount{}).
		Where("id = ?", userID).
		Update("study_days", int(studyDays)).Error; err != nil {
		return nil, err
	}

	seconds := studySecondsForDaily(daily)
	return &dto.StudyTimeVO{
		StudySecondsToday: seconds,
		StudyHoursToday:   float64(seconds) / 3600,
	}, nil
}

func (s *UserService) findRecentLearningBank(userID int64) (*model.QuestionBank, error) {
	completedQuestionSubQuery := repository.DB.Model(&model.UserQuestionProgress{}).
		Select("bank_id, MAX(updated_at) AS last_practiced_at").
		Where("user_id = ? AND completed = ?", userID, true).
		Group("bank_id")

	var bank model.QuestionBank
	err := repository.DB.Model(&model.QuestionBank{}).
		Joins("JOIN (?) recent ON recent.bank_id = question_bank.id", completedQuestionSubQuery).
		Where("question_bank.owner_user_id = ? OR question_bank.is_public = ?", userID, true).
		Order("recent.last_practiced_at DESC").
		First(&bank).Error
	if err == nil {
		return &bank, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	questionSubQuery := repository.DB.Model(&model.QuestionItem{}).
		Select("bank_id, MAX(updated_at) AS last_question_at").
		Group("bank_id")

	bank = model.QuestionBank{}
	err = repository.DB.Model(&model.QuestionBank{}).
		Joins("JOIN (?) recent ON recent.bank_id = question_bank.id", questionSubQuery).
		Where("question_bank.owner_user_id = ?", userID).
		Order("recent.last_question_at DESC").
		First(&bank).Error
	if err == nil {
		return &bank, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return nil, err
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

func (s *UserService) UpdateProfile(userID int64, req dto.UpdateProfileRequest) (*dto.ProfileVO, error) {
	var user model.UserAccount
	if err := repository.DB.First(&user, userID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	changed := false
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("昵称不能为空")
		}
		if len([]rune(name)) > 32 {
			return nil, errors.New("昵称不能超过 32 个字符")
		}
		user.Nickname = name
		changed = true
	}

	if req.AvatarURL != nil {
		avatarURL := strings.TrimSpace(*req.AvatarURL)
		if len(avatarURL) > 255 {
			return nil, errors.New("头像地址过长")
		}
		if avatarURL != "" &&
			!strings.HasPrefix(avatarURL, "http://") &&
			!strings.HasPrefix(avatarURL, "https://") {
			return nil, errors.New("头像地址必须是有效的 URL")
		}
		user.AvatarURL = avatarURL
		changed = true
	}

	if changed {
		if err := repository.DB.Save(&user).Error; err != nil {
			return nil, err
		}
	}

	return s.GetProfile(userID)
}

func (s *UserService) GetStatsAnalysis(userID int64) (*dto.StatsAnalysisVO, error) {
	var user model.UserAccount
	if err := repository.DB.First(&user, userID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}

	totalCompleted, totalCorrect, err := s.questionStats(userID, time.Time{}, time.Time{})
	if err != nil {
		return nil, err
	}
	accuracyRate := percentage(totalCorrect, totalCompleted)

	now := time.Now()
	currentWeekStart := now.AddDate(0, 0, -7)
	previousWeekStart := now.AddDate(0, 0, -14)
	currentWeekCompleted, _, err := s.questionStats(userID, currentWeekStart, time.Time{})
	if err != nil {
		return nil, err
	}
	previousWeekCompleted, _, err := s.questionStats(userID, previousWeekStart, currentWeekStart)
	if err != nil {
		return nil, err
	}
	weeklyIncreasePercent := growthPercent(currentWeekCompleted, previousWeekCompleted)

	totalHours, err := s.totalStudyHours(userID)
	if err != nil {
		return nil, err
	}
	radarChart, err := s.buildStatsRadarChart(userID, now.AddDate(0, 0, -30))
	if err != nil {
		return nil, err
	}
	tags := buildStatsAnalysisTags(totalCompleted, accuracyRate, weeklyIncreasePercent, radarChart)

	recommendBank, err := s.findRecentLearningBank(userID)
	if err != nil {
		return nil, err
	}
	recommendation := buildStatsRecommendation(recommendBank)

	return &dto.StatsAnalysisVO{
		TotalQuestions:        int(totalCompleted),
		WeeklyIncreasePercent: weeklyIncreasePercent,
		AccuracyRate:          accuracyRate,
		TotalHours:            totalHours,
		FocusLevel:            fmt.Sprintf("Lv.%d 资深学者", user.LevelNum),
		RadarChart:            radarChart,
		AnalysisTags:          tags,
		AiRecommendation:      recommendation,
	}, nil
}

func (s *UserService) questionStats(userID int64, start time.Time, end time.Time) (int64, int64, error) {
	return s.questionStatsWithDB(repository.DB, userID, start, end)
}

func (s *UserService) questionStatsWithDB(db *gorm.DB, userID int64, start time.Time, end time.Time) (int64, int64, error) {
	query := db.Model(&model.UserQuestionProgress{}).
		Select("COUNT(*) AS completed, COALESCE(SUM(CASE WHEN user_question_progress.correct_flag = ? THEN 1 ELSE 0 END), 0) AS correct", true).
		Joins("JOIN question_bank ON question_bank.id = user_question_progress.bank_id").
		Where("user_question_progress.user_id = ? AND question_bank.deleted_at IS NULL AND user_question_progress.completed = ?", userID, true)
	if !start.IsZero() {
		query = query.Where("user_question_progress.updated_at >= ?", start)
	}
	if !end.IsZero() {
		query = query.Where("user_question_progress.updated_at < ?", end)
	}

	var stats statsQuestionAggregate
	if err := query.Scan(&stats).Error; err != nil {
		return 0, 0, err
	}
	return stats.Completed, stats.Correct, nil
}

func (s *UserService) totalStudyHours(userID int64) (int, error) {
	var total float64
	if err := repository.DB.Model(&model.UserStudyDaily{}).
		Where("user_id = ?", userID).
		Select("COALESCE(SUM(CASE WHEN study_seconds > 0 THEN study_seconds / 3600.0 ELSE study_hours END), 0)").
		Scan(&total).Error; err != nil {
		return 0, err
	}
	return int(math.Round(total)), nil
}

func (s *UserService) buildStatsRadarChart(userID int64, start time.Time) ([]dto.StatsRadarItemVO, error) {
	var rows []statsQuestionTypeAggregate
	query := repository.DB.Model(&model.UserQuestionProgress{}).
		Select("question_item.question_type, COUNT(*) AS completed, COALESCE(SUM(CASE WHEN user_question_progress.correct_flag = ? THEN 1 ELSE 0 END), 0) AS correct", true).
		Joins("JOIN question_item ON question_item.id = user_question_progress.question_id").
		Joins("JOIN question_bank ON question_bank.id = user_question_progress.bank_id").
		Where("user_question_progress.user_id = ? AND question_bank.deleted_at IS NULL AND user_question_progress.completed = ?", userID, true)
	if !start.IsZero() {
		query = query.Where("user_question_progress.updated_at >= ?", start)
	}
	if err := query.Group("question_item.question_type").Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 && !start.IsZero() {
		return s.buildStatsRadarChart(userID, time.Time{})
	}

	return buildRadarItems(rows), nil
}

func buildRadarItems(rows []statsQuestionTypeAggregate) []dto.StatsRadarItemVO {
	order := []string{"single", "multi", "judge", "blank", "open"}
	aggregates := make(map[string]statsQuestionAggregate, len(rows))
	for _, row := range rows {
		questionType := normalizeQuestionType(row.QuestionType)
		item := aggregates[questionType]
		item.Completed += row.Completed
		item.Correct += row.Correct
		aggregates[questionType] = item
	}

	result := make([]dto.StatsRadarItemVO, 0, len(aggregates))
	for _, questionType := range order {
		item, ok := aggregates[questionType]
		if !ok || item.Completed == 0 {
			continue
		}
		result = append(result, dto.StatsRadarItemVO{
			Subject: questionTypeLabel(questionType),
			Score:   int(math.Round(percentage(item.Correct, item.Completed))),
		})
		delete(aggregates, questionType)
	}
	for questionType, item := range aggregates {
		if item.Completed == 0 {
			continue
		}
		result = append(result, dto.StatsRadarItemVO{
			Subject: questionTypeLabel(questionType),
			Score:   int(math.Round(percentage(item.Correct, item.Completed))),
		})
	}
	return result
}

func buildStatsAnalysisTags(
	totalCompleted int64,
	accuracyRate float64,
	weeklyIncreasePercent int,
	radarChart []dto.StatsRadarItemVO,
) []dto.StatsAnalysisTagVO {
	tags := make([]dto.StatsAnalysisTagVO, 0, 3)
	if totalCompleted == 0 {
		return []dto.StatsAnalysisTagVO{
			{Tag: "先完成几道题，系统会自动生成分析", Type: "warning"},
		}
	}

	if accuracyRate >= 85 {
		tags = append(tags, dto.StatsAnalysisTagVO{Tag: "正确率表现优秀", Type: "positive"})
	} else if accuracyRate >= 60 {
		tags = append(tags, dto.StatsAnalysisTagVO{Tag: "正确率稳定，可继续提升速度", Type: "positive"})
	} else {
		tags = append(tags, dto.StatsAnalysisTagVO{Tag: "正确率偏低，建议先复盘错题", Type: "warning"})
	}

	if weeklyIncreasePercent > 0 {
		tags = append(tags, dto.StatsAnalysisTagVO{Tag: fmt.Sprintf("近 7 天刷题量提升 %d%%", weeklyIncreasePercent), Type: "positive"})
	} else if weeklyIncreasePercent < 0 {
		tags = append(tags, dto.StatsAnalysisTagVO{Tag: "近 7 天练习量有所下降", Type: "warning"})
	}

	if weakType := weakestRadarType(radarChart); weakType != "" {
		tags = append(tags, dto.StatsAnalysisTagVO{Tag: fmt.Sprintf("%s 需要重点巩固", weakType), Type: "warning"})
	}
	return tags
}

func weakestRadarType(radarChart []dto.StatsRadarItemVO) string {
	if len(radarChart) == 0 {
		return ""
	}
	weakest := radarChart[0]
	for _, item := range radarChart[1:] {
		if item.Score < weakest.Score {
			weakest = item
		}
	}
	if weakest.Score >= 70 {
		return ""
	}
	return weakest.Subject
}

func buildStatsRecommendation(bank *model.QuestionBank) dto.StatsAiRecommendationVO {
	if bank == nil {
		return dto.StatsAiRecommendationVO{
			Title:     "先建立有效练习数据",
			Desc:      "导入题目并完成首轮练习后，系统会根据正确率和薄弱题型给出建议",
			ActionUrl: "/banks",
		}
	}

	remainQuestions := bank.TotalCount - bank.StudiedCount
	if remainQuestions < 0 {
		remainQuestions = 0
	}

	actionURL := fmt.Sprintf("/bank_detail/%d", bank.ID)
	if remainQuestions > 0 {
		return dto.StatsAiRecommendationVO{
			Title:     bank.Name,
			Desc:      fmt.Sprintf("还有 %d 题未完成，建议继续推进这个题库", remainQuestions),
			ActionUrl: actionURL,
		}
	}
	return dto.StatsAiRecommendationVO{
		Title:     bank.Name,
		Desc:      "这个题库已完成，建议进入错题复盘或导出试卷巩固",
		ActionUrl: actionURL,
	}
}

func percentage(part int64, total int64) float64 {
	if total <= 0 {
		return 0
	}
	return math.Round(float64(part)*1000/float64(total)) / 10
}

func growthPercent(current int64, previous int64) int {
	if previous <= 0 {
		if current > 0 {
			return 100
		}
		return 0
	}
	return int(math.Round(float64(current-previous) * 100 / float64(previous)))
}
