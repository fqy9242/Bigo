package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const (
	dailyQuestionStrategyBalanced        = "balanced"
	dailyQuestionStrategyUnansweredFirst = "unanswered_first"
	dailyQuestionStrategyWrongFirst      = "wrong_first"
	dailyQuestionStrategyRandom          = "random"
	dailyQuestionMaxCount                = 10
	dailyQuestionMaxAvoidRepeatDays      = 3650
)

var dailyQuestionTypes = map[string]struct{}{
	"single": {},
	"multi":  {},
	"judge":  {},
	"blank":  {},
	"open":   {},
}

type DailyQuestionService struct {
	now      func() time.Time
	location *time.Location
}

var DefaultDailyQuestionService = newDailyQuestionService()

type normalizedDailyQuestionConfig struct {
	Enabled         bool
	BankIDs         []int64
	QuestionTypes   []string
	Chapters        []string
	Strategy        string
	QuestionCount   int
	Weekdays        []int
	AvoidRepeatDays int
}

type dailyQuestionCandidate struct {
	Item        model.QuestionItem
	Unanswered  bool
	Wrong       bool
	Recent      bool
	InWrongBook bool
}

type dailyBankAssignmentCount struct {
	BankID int64
	Count  int64
}

func newDailyQuestionService() *DailyQuestionService {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		location = time.FixedZone("Asia/Shanghai", 8*60*60)
	}
	return &DailyQuestionService{now: time.Now, location: location}
}

func (s *DailyQuestionService) GetConfig(userID int64) (*dto.DailyQuestionConfigVO, error) {
	config, err := s.latestConfig(repository.DB, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		result := defaultDailyQuestionConfigVO()
		return &result, nil
	}
	if err != nil {
		return nil, err
	}
	result, err := dailyQuestionConfigVO(*config, s.location)
	return &result, err
}

func (s *DailyQuestionService) SaveConfig(userID int64, req dto.SaveDailyQuestionConfigRequest) (*dto.DailyQuestionConfigVO, error) {
	normalized, err := normalizeDailyQuestionConfig(req)
	if err != nil {
		return nil, err
	}
	if err := s.validateReadableBanks(repository.DB, userID, normalized.BankIDs, normalized.Enabled); err != nil {
		return nil, err
	}

	today := s.localDate(s.now())
	latest, latestErr := s.latestConfig(repository.DB, userID)
	hasExisting := latestErr == nil
	if latestErr != nil && !errors.Is(latestErr, gorm.ErrRecordNotFound) {
		return nil, latestErr
	}
	effectiveDate := dailyQuestionConfigEffectiveDate(hasExisting, latest, today)
	config, err := buildDailyQuestionConfig(userID, effectiveDate, normalized)
	if err != nil {
		return nil, err
	}

	updates := map[string]any{
		"enabled":             config.Enabled,
		"bank_ids_json":       config.BankIDsJSON,
		"question_types_json": config.QuestionTypesJSON,
		"chapters_json":       config.ChaptersJSON,
		"strategy":            config.Strategy,
		"question_count":      config.QuestionCount,
		"weekdays_json":       config.WeekdaysJSON,
		"avoid_repeat_days":   config.AvoidRepeatDays,
		"updated_at":          s.now(),
	}
	if err := repository.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "effective_date"}},
		DoUpdates: clause.Assignments(updates),
	}).Create(&config).Error; err != nil {
		return nil, err
	}
	if err := repository.DB.Where("user_id = ? AND effective_date = ?", userID, effectiveDate).First(&config).Error; err != nil {
		return nil, err
	}
	result, err := dailyQuestionConfigVO(config, s.location)
	return &result, err
}

func (s *DailyQuestionService) Today(userID int64) (*dto.DailyQuestionTodayVO, error) {
	today := s.localDate(s.now())
	latest, latestErr := s.latestConfig(repository.DB, userID)
	if latestErr != nil && !errors.Is(latestErr, gorm.ErrRecordNotFound) {
		return nil, latestErr
	}
	configured := latestErr == nil

	active, activeErr := s.activeConfig(repository.DB, userID, today)
	if activeErr != nil && !errors.Is(activeErr, gorm.ErrRecordNotFound) {
		return nil, activeErr
	}
	result := &dto.DailyQuestionTodayVO{Configured: configured}
	if activeErr == nil {
		configVO, err := dailyQuestionConfigVO(*active, s.location)
		if err != nil {
			return nil, err
		}
		result.Config = &configVO
	} else if configured {
		configVO, err := dailyQuestionConfigVO(*latest, s.location)
		if err != nil {
			return nil, err
		}
		result.Config = &configVO
	}

	var existing model.DailyQuestionAssignment
	assignmentErr := repository.DB.Where("user_id = ? AND assignment_date = ?", userID, today).First(&existing).Error
	if assignmentErr == nil {
		assignmentVO, err := dailyQuestionAssignmentVO(existing, s.location)
		if err != nil {
			return nil, err
		}
		result.Scheduled = true
		result.Assignment = &assignmentVO
		return result, nil
	}
	if !errors.Is(assignmentErr, gorm.ErrRecordNotFound) {
		return nil, assignmentErr
	}
	if activeErr != nil || !active.Enabled || !dailyQuestionRunsOn(*active, today) {
		return result, nil
	}

	result.Scheduled = true
	assignment, err := s.generateAssignment(repository.DB, userID, today, *active)
	if err != nil {
		return nil, err
	}
	assignmentVO, err := dailyQuestionAssignmentVO(*assignment, s.location)
	if err != nil {
		return nil, err
	}
	result.Assignment = &assignmentVO
	return result, nil
}

func (s *DailyQuestionService) MarkProgress(userID, questionID int64) (*dto.DailyQuestionAssignmentVO, error) {
	if questionID <= 0 {
		return nil, errors.New("题目编号无效")
	}
	today := s.localDate(s.now())
	var assignment model.DailyQuestionAssignment
	err := repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND assignment_date = ?", userID, today).
			First(&assignment).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("今日暂无每日一题任务")
			}
			return err
		}
		if assignment.Status == model.DailyQuestionStatusSkipped {
			return errors.New("今日任务已跳过")
		}
		questionIDs := decodeInt64List(assignment.QuestionIDsJSON)
		if !containsInt64(questionIDs, questionID) {
			return errors.New("该题目不属于今日任务")
		}
		completedIDs := decodeInt64List(assignment.CompletedQuestionIDsJSON)
		if !containsInt64(completedIDs, questionID) {
			completedIDs = append(completedIDs, questionID)
			completedIDs = orderCompletedQuestionIDs(questionIDs, completedIDs)
		}
		status := model.DailyQuestionStatusPending
		if len(questionIDs) > 0 && len(completedIDs) == len(questionIDs) {
			status = model.DailyQuestionStatusCompleted
		}
		completedJSON, marshalErr := json.Marshal(completedIDs)
		if marshalErr != nil {
			return marshalErr
		}
		updatedAt := s.now()
		if err := tx.Model(&assignment).Updates(map[string]any{
			"completed_question_ids_json": string(completedJSON),
			"status":                      status,
			"updated_at":                  updatedAt,
		}).Error; err != nil {
			return err
		}
		assignment.CompletedQuestionIDsJSON = string(completedJSON)
		assignment.Status = status
		assignment.UpdatedAt = updatedAt
		return nil
	})
	if err != nil {
		return nil, err
	}
	result, err := dailyQuestionAssignmentVO(assignment, s.location)
	return &result, err
}

// MarkProgressIfAssigned keeps daily-task progress in the same transaction as
// a normal practice submission. Questions answered from any entry point still
// complete the matching task, while unrelated submissions are ignored.
func (s *DailyQuestionService) MarkProgressIfAssigned(tx *gorm.DB, userID, bankID, questionID int64) error {
	if tx == nil || userID <= 0 || bankID <= 0 || questionID <= 0 {
		return nil
	}
	today := s.localDate(s.now())
	var assignment model.DailyQuestionAssignment
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("user_id = ? AND assignment_date = ?", userID, today).
		First(&assignment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	if assignment.BankID != bankID || assignment.Status != model.DailyQuestionStatusPending {
		return nil
	}
	questionIDs := decodeInt64List(assignment.QuestionIDsJSON)
	if !containsInt64(questionIDs, questionID) {
		return nil
	}
	completedIDs := decodeInt64List(assignment.CompletedQuestionIDsJSON)
	if containsInt64(completedIDs, questionID) {
		return nil
	}
	completedIDs = orderCompletedQuestionIDs(questionIDs, append(completedIDs, questionID))
	completedJSON, err := json.Marshal(completedIDs)
	if err != nil {
		return err
	}
	status := model.DailyQuestionStatusPending
	if len(questionIDs) > 0 && len(completedIDs) == len(questionIDs) {
		status = model.DailyQuestionStatusCompleted
	}
	return tx.Model(&assignment).Updates(map[string]any{
		"completed_question_ids_json": string(completedJSON),
		"status":                      status,
		"updated_at":                  s.now(),
	}).Error
}

func (s *DailyQuestionService) SkipToday(userID int64) (*dto.DailyQuestionAssignmentVO, error) {
	today := s.localDate(s.now())
	var assignment model.DailyQuestionAssignment
	err := repository.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND assignment_date = ?", userID, today).
			First(&assignment).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return errors.New("今日暂无每日一题任务")
			}
			return err
		}
		if assignment.Status == model.DailyQuestionStatusCompleted {
			return errors.New("今日任务已完成，不能跳过")
		}
		if assignment.Status == model.DailyQuestionStatusSkipped {
			return nil
		}
		updatedAt := s.now()
		if err := tx.Model(&assignment).Updates(map[string]any{
			"status":     model.DailyQuestionStatusSkipped,
			"updated_at": updatedAt,
		}).Error; err != nil {
			return err
		}
		assignment.Status = model.DailyQuestionStatusSkipped
		assignment.UpdatedAt = updatedAt
		return nil
	})
	if err != nil {
		return nil, err
	}
	result, err := dailyQuestionAssignmentVO(assignment, s.location)
	return &result, err
}

func (s *DailyQuestionService) History(userID int64, page, pageSize int) (*dto.DailyQuestionHistoryPageVO, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 50 {
		pageSize = 50
	}
	query := repository.DB.Model(&model.DailyQuestionAssignment{}).Where("user_id = ?", userID)
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var assignments []model.DailyQuestionAssignment
	if err := query.Order("assignment_date DESC, id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&assignments).Error; err != nil {
		return nil, err
	}
	list := make([]dto.DailyQuestionAssignmentVO, 0, len(assignments))
	for _, assignment := range assignments {
		item, err := dailyQuestionAssignmentVO(assignment, s.location)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return &dto.DailyQuestionHistoryPageVO{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *DailyQuestionService) generateAssignment(db *gorm.DB, userID int64, date time.Time, config model.DailyQuestionConfig) (*model.DailyQuestionAssignment, error) {
	normalized, err := normalizedConfigFromModel(config)
	if err != nil {
		return nil, err
	}
	banks, candidates, assignmentCounts, err := s.loadCandidates(db, userID, date, normalized)
	if err != nil {
		return nil, err
	}
	seed := fmt.Sprintf("%d:%s", userID, date.Format("2006-01-02"))
	bankID, selected := selectDailyQuestionCandidates(candidates, assignmentCounts, normalized.Strategy, normalized.QuestionCount, seed)
	if bankID == 0 || len(selected) == 0 {
		return nil, errors.New("当前筛选条件下没有可用题目，请调整每日一题配置")
	}
	bank := banks[bankID]
	chapterName := s.resolveBankChapter(db, bank)
	questionIDs := make([]int64, 0, len(selected))
	questions := make([]dto.BankQuestionVO, 0, len(selected))
	for _, candidate := range selected {
		questionIDs = append(questionIDs, candidate.Item.ID)
		question := toBankQuestionVO(candidate.Item, chapterName)
		question.Completed = false
		question.Correct = nil
		question.InWrongBook = candidate.InWrongBook
		question.Note = nil
		questions = append(questions, question)
	}
	questionIDsJSON, err := json.Marshal(questionIDs)
	if err != nil {
		return nil, err
	}
	questionsJSON, err := json.Marshal(questions)
	if err != nil {
		return nil, err
	}
	assignment := model.DailyQuestionAssignment{
		UserID:                   userID,
		AssignmentDate:           date,
		BankID:                   bankID,
		BankName:                 bank.Name,
		QuestionIDsJSON:          string(questionIDsJSON),
		QuestionsJSON:            string(questionsJSON),
		CompletedQuestionIDsJSON: "[]",
		Status:                   model.DailyQuestionStatusPending,
	}
	if err := db.Create(&assignment).Error; err != nil {
		// A concurrent request may have won the unique user/date insert. Return
		// that stable assignment rather than changing today's questions.
		var existing model.DailyQuestionAssignment
		if findErr := db.Where("user_id = ? AND assignment_date = ?", userID, date).First(&existing).Error; findErr == nil {
			return &existing, nil
		}
		return nil, err
	}
	return &assignment, nil
}

func (s *DailyQuestionService) loadCandidates(db *gorm.DB, userID int64, date time.Time, config normalizedDailyQuestionConfig) (map[int64]model.QuestionBank, []dailyQuestionCandidate, map[int64]int64, error) {
	var bankRows []model.QuestionBank
	if err := db.Where("id IN ? AND (owner_user_id = ? OR (is_public = ? AND status = ?))", config.BankIDs, userID, true, model.BankStatusPublished).
		Find(&bankRows).Error; err != nil {
		return nil, nil, nil, err
	}
	banks := make(map[int64]model.QuestionBank, len(bankRows))
	bankIDs := make([]int64, 0, len(bankRows))
	for _, bank := range bankRows {
		banks[bank.ID] = bank
		bankIDs = append(bankIDs, bank.ID)
	}
	if len(bankIDs) == 0 {
		return nil, nil, nil, errors.New("配置的题库已不可访问，请重新选择题库")
	}

	var items []model.QuestionItem
	if err := db.Where("bank_id IN ?", bankIDs).Order("bank_id ASC, sort_no ASC, id ASC").Find(&items).Error; err != nil {
		return nil, nil, nil, err
	}
	filtered := filterDailyQuestionItems(items, config.QuestionTypes, config.Chapters)
	questionIDs := make([]int64, 0, len(filtered))
	for _, item := range filtered {
		questionIDs = append(questionIDs, item.ID)
	}

	progressMap := make(map[int64]model.UserQuestionProgress)
	if len(questionIDs) > 0 {
		var progresses []model.UserQuestionProgress
		if err := db.Where("user_id = ? AND question_id IN ?", userID, questionIDs).Find(&progresses).Error; err != nil {
			return nil, nil, nil, err
		}
		for _, progress := range progresses {
			progressMap[progress.QuestionID] = progress
		}
	}

	wrongBookmarks := make(map[int64]bool)
	if len(questionIDs) > 0 {
		var bookmarks []model.UserWrongQuestionBookmark
		if err := db.Where("user_id = ? AND question_id IN ?", userID, questionIDs).Find(&bookmarks).Error; err != nil {
			return nil, nil, nil, err
		}
		for _, bookmark := range bookmarks {
			wrongBookmarks[bookmark.QuestionID] = true
		}
	}

	recentQuestionIDs := make(map[int64]bool)
	if config.AvoidRepeatDays > 0 {
		start := date.AddDate(0, 0, -config.AvoidRepeatDays)
		var recentAssignments []model.DailyQuestionAssignment
		if err := db.Select("question_ids_json").Where(
			"user_id = ? AND assignment_date >= ? AND assignment_date < ?", userID, start, date,
		).Find(&recentAssignments).Error; err != nil {
			return nil, nil, nil, err
		}
		for _, assignment := range recentAssignments {
			for _, questionID := range decodeInt64List(assignment.QuestionIDsJSON) {
				recentQuestionIDs[questionID] = true
			}
		}
	}

	candidates := make([]dailyQuestionCandidate, 0, len(filtered))
	for _, item := range filtered {
		progress, hasProgress := progressMap[item.ID]
		isWrongProgress := hasProgress && progress.Completed && progress.CorrectFlag != nil && !*progress.CorrectFlag
		isWrong := isWrongProgress || wrongBookmarks[item.ID]
		candidates = append(candidates, dailyQuestionCandidate{
			Item:        item,
			Unanswered:  !hasProgress || !progress.Completed,
			Wrong:       isWrong,
			Recent:      recentQuestionIDs[item.ID],
			InWrongBook: isWrong,
		})
	}

	assignmentCounts := make(map[int64]int64)
	var counts []dailyBankAssignmentCount
	if err := db.Model(&model.DailyQuestionAssignment{}).
		Select("bank_id, COUNT(*) AS count").
		Where("user_id = ? AND bank_id IN ?", userID, bankIDs).
		Group("bank_id").Scan(&counts).Error; err != nil {
		return nil, nil, nil, err
	}
	for _, count := range counts {
		assignmentCounts[count.BankID] = count.Count
	}
	return banks, candidates, assignmentCounts, nil
}

func (s *DailyQuestionService) validateReadableBanks(db *gorm.DB, userID int64, bankIDs []int64, required bool) error {
	if len(bankIDs) == 0 {
		if required {
			return errors.New("启用每日一题时请至少选择一个题库")
		}
		return nil
	}
	var count int64
	if err := db.Model(&model.QuestionBank{}).
		Where("id IN ? AND (owner_user_id = ? OR (is_public = ? AND status = ?))", bankIDs, userID, true, model.BankStatusPublished).
		Count(&count).Error; err != nil {
		return err
	}
	if int(count) != len(bankIDs) {
		return errors.New("所选题库不存在、未公开或无权访问")
	}
	return nil
}

func (s *DailyQuestionService) latestConfig(db *gorm.DB, userID int64) (*model.DailyQuestionConfig, error) {
	var config model.DailyQuestionConfig
	err := db.Where("user_id = ?", userID).Order("effective_date DESC, id DESC").First(&config).Error
	return &config, err
}

func (s *DailyQuestionService) activeConfig(db *gorm.DB, userID int64, date time.Time) (*model.DailyQuestionConfig, error) {
	var config model.DailyQuestionConfig
	err := db.Where("user_id = ? AND effective_date <= ?", userID, date).
		Order("effective_date DESC, id DESC").First(&config).Error
	return &config, err
}

func (s *DailyQuestionService) localDate(value time.Time) time.Time {
	local := value.In(s.location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, s.location)
}

func (s *DailyQuestionService) resolveBankChapter(db *gorm.DB, bank model.QuestionBank) string {
	if bank.CategoryID == 0 {
		return ""
	}
	var category model.CourseCategory
	if err := db.Where("id = ? AND owner_user_id = ?", bank.CategoryID, bank.OwnerUserID).First(&category).Error; err != nil {
		return ""
	}
	return strings.TrimSpace(category.Name)
}

func normalizeDailyQuestionConfig(req dto.SaveDailyQuestionConfigRequest) (normalizedDailyQuestionConfig, error) {
	result := normalizedDailyQuestionConfig{
		Enabled:         req.Enabled,
		BankIDs:         uniquePositiveInt64s(req.BankIDs),
		QuestionCount:   req.QuestionCount,
		AvoidRepeatDays: req.AvoidRepeatDays,
	}
	if result.QuestionCount == 0 {
		result.QuestionCount = 1
	}
	if result.QuestionCount < 1 || result.QuestionCount > dailyQuestionMaxCount {
		return result, errors.New("每日题量必须在 1 到 10 之间")
	}
	if result.AvoidRepeatDays < 0 || result.AvoidRepeatDays > dailyQuestionMaxAvoidRepeatDays {
		return result, errors.New("避免重复天数必须在 0 到 3650 之间")
	}
	strategy := strings.ToLower(strings.TrimSpace(req.Strategy))
	if strategy == "" {
		strategy = dailyQuestionStrategyBalanced
	}
	switch strategy {
	case dailyQuestionStrategyBalanced, dailyQuestionStrategyUnansweredFirst, dailyQuestionStrategyWrongFirst, dailyQuestionStrategyRandom:
		result.Strategy = strategy
	default:
		return result, errors.New("每日一题选题策略无效")
	}

	typeSeen := make(map[string]bool)
	for _, value := range req.QuestionTypes {
		questionType := strings.ToLower(strings.TrimSpace(value))
		if _, ok := dailyQuestionTypes[questionType]; !ok {
			return result, fmt.Errorf("不支持的题型：%s", strings.TrimSpace(value))
		}
		if !typeSeen[questionType] {
			typeSeen[questionType] = true
			result.QuestionTypes = append(result.QuestionTypes, questionType)
		}
	}
	sort.Strings(result.QuestionTypes)

	chapterSeen := make(map[string]bool)
	for _, value := range req.Chapters {
		chapter := strings.TrimSpace(value)
		key := strings.ToLower(chapter)
		if chapter == "" || chapterSeen[key] {
			continue
		}
		chapterSeen[key] = true
		result.Chapters = append(result.Chapters, chapter)
	}
	sort.Slice(result.Chapters, func(i, j int) bool {
		return strings.ToLower(result.Chapters[i]) < strings.ToLower(result.Chapters[j])
	})

	weekdaySeen := make(map[int]bool)
	for _, weekday := range req.Weekdays {
		if weekday < 1 || weekday > 7 {
			return result, errors.New("学习日必须为 1（周一）到 7（周日）")
		}
		weekdaySeen[weekday] = true
	}
	if len(weekdaySeen) == 0 {
		for weekday := 1; weekday <= 7; weekday++ {
			weekdaySeen[weekday] = true
		}
	}
	for weekday := 1; weekday <= 7; weekday++ {
		if weekdaySeen[weekday] {
			result.Weekdays = append(result.Weekdays, weekday)
		}
	}
	return result, nil
}

func buildDailyQuestionConfig(userID int64, effectiveDate time.Time, config normalizedDailyQuestionConfig) (model.DailyQuestionConfig, error) {
	bankIDsJSON, err := json.Marshal(config.BankIDs)
	if err != nil {
		return model.DailyQuestionConfig{}, err
	}
	questionTypesJSON, err := json.Marshal(config.QuestionTypes)
	if err != nil {
		return model.DailyQuestionConfig{}, err
	}
	chaptersJSON, err := json.Marshal(config.Chapters)
	if err != nil {
		return model.DailyQuestionConfig{}, err
	}
	weekdaysJSON, err := json.Marshal(config.Weekdays)
	if err != nil {
		return model.DailyQuestionConfig{}, err
	}
	return model.DailyQuestionConfig{
		UserID:            userID,
		EffectiveDate:     effectiveDate,
		Enabled:           config.Enabled,
		BankIDsJSON:       string(bankIDsJSON),
		QuestionTypesJSON: string(questionTypesJSON),
		ChaptersJSON:      string(chaptersJSON),
		Strategy:          config.Strategy,
		QuestionCount:     config.QuestionCount,
		WeekdaysJSON:      string(weekdaysJSON),
		AvoidRepeatDays:   config.AvoidRepeatDays,
	}, nil
}

func normalizedConfigFromModel(config model.DailyQuestionConfig) (normalizedDailyQuestionConfig, error) {
	var bankIDs []int64
	var questionTypes []string
	var chapters []string
	var weekdays []int
	if err := decodeJSONList(config.BankIDsJSON, &bankIDs); err != nil {
		return normalizedDailyQuestionConfig{}, err
	}
	if err := decodeJSONList(config.QuestionTypesJSON, &questionTypes); err != nil {
		return normalizedDailyQuestionConfig{}, err
	}
	if err := decodeJSONList(config.ChaptersJSON, &chapters); err != nil {
		return normalizedDailyQuestionConfig{}, err
	}
	if err := decodeJSONList(config.WeekdaysJSON, &weekdays); err != nil {
		return normalizedDailyQuestionConfig{}, err
	}
	return normalizeDailyQuestionConfig(dto.SaveDailyQuestionConfigRequest{
		Enabled:         config.Enabled,
		BankIDs:         bankIDs,
		QuestionTypes:   questionTypes,
		Chapters:        chapters,
		Strategy:        config.Strategy,
		QuestionCount:   config.QuestionCount,
		Weekdays:        weekdays,
		AvoidRepeatDays: config.AvoidRepeatDays,
	})
}

func dailyQuestionConfigVO(config model.DailyQuestionConfig, location *time.Location) (dto.DailyQuestionConfigVO, error) {
	normalized, err := normalizedConfigFromModel(config)
	if err != nil {
		return dto.DailyQuestionConfigVO{}, err
	}
	return dto.DailyQuestionConfigVO{
		Enabled:         normalized.Enabled,
		BankIDs:         nonNilInt64s(normalized.BankIDs),
		QuestionTypes:   nonNilStrings(normalized.QuestionTypes),
		Chapters:        nonNilStrings(normalized.Chapters),
		Strategy:        normalized.Strategy,
		QuestionCount:   normalized.QuestionCount,
		Weekdays:        nonNilInts(normalized.Weekdays),
		AvoidRepeatDays: normalized.AvoidRepeatDays,
		EffectiveDate:   config.EffectiveDate.In(location).Format("2006-01-02"),
	}, nil
}

func defaultDailyQuestionConfigVO() dto.DailyQuestionConfigVO {
	return dto.DailyQuestionConfigVO{
		BankIDs:         []int64{},
		QuestionTypes:   []string{},
		Chapters:        []string{},
		Strategy:        dailyQuestionStrategyBalanced,
		QuestionCount:   1,
		Weekdays:        []int{1, 2, 3, 4, 5, 6, 7},
		AvoidRepeatDays: 30,
	}
}

func dailyQuestionAssignmentVO(assignment model.DailyQuestionAssignment, location *time.Location) (dto.DailyQuestionAssignmentVO, error) {
	questionIDs := decodeInt64List(assignment.QuestionIDsJSON)
	completedIDs := orderCompletedQuestionIDs(questionIDs, decodeInt64List(assignment.CompletedQuestionIDsJSON))
	var questions []dto.BankQuestionVO
	if err := decodeJSONList(assignment.QuestionsJSON, &questions); err != nil {
		return dto.DailyQuestionAssignmentVO{}, errors.New("每日一题快照数据损坏")
	}
	completedMap := make(map[int64]bool, len(completedIDs))
	for _, questionID := range completedIDs {
		completedMap[questionID] = true
	}
	for index := range questions {
		questions[index].Completed = completedMap[questions[index].ID]
	}
	return dto.DailyQuestionAssignmentVO{
		ID:                   assignment.ID,
		Date:                 assignment.AssignmentDate.In(location).Format("2006-01-02"),
		BankID:               assignment.BankID,
		BankName:             assignment.BankName,
		QuestionIDs:          nonNilInt64s(questionIDs),
		Questions:            nonNilQuestions(questions),
		Status:               assignment.Status,
		CompletedQuestionIDs: nonNilInt64s(completedIDs),
		TotalCount:           len(questionIDs),
		CompletedCount:       len(completedIDs),
		CreatedAt:            assignment.CreatedAt.In(location).Format("2006-01-02 15:04:05"),
		UpdatedAt:            assignment.UpdatedAt.In(location).Format("2006-01-02 15:04:05"),
	}, nil
}

func dailyQuestionConfigEffectiveDate(hasExisting bool, latest *model.DailyQuestionConfig, today time.Time) time.Time {
	if !hasExisting || latest == nil {
		return today
	}
	tomorrow := today.AddDate(0, 0, 1)
	if latest.EffectiveDate.After(today) {
		return latest.EffectiveDate
	}
	return tomorrow
}

func dailyQuestionRunsOn(config model.DailyQuestionConfig, date time.Time) bool {
	weekdays := []int{}
	if err := decodeJSONList(config.WeekdaysJSON, &weekdays); err != nil {
		return false
	}
	weekday := int(date.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	for _, configured := range weekdays {
		if configured == weekday {
			return true
		}
	}
	return false
}

func filterDailyQuestionItems(items []model.QuestionItem, questionTypes, chapters []string) []model.QuestionItem {
	typeSet := make(map[string]bool, len(questionTypes))
	for _, questionType := range questionTypes {
		typeSet[questionType] = true
	}
	chapterSet := make(map[string]bool, len(chapters))
	for _, chapter := range chapters {
		chapterSet[strings.ToLower(strings.TrimSpace(chapter))] = true
	}
	result := make([]model.QuestionItem, 0, len(items))
	for _, item := range items {
		if len(typeSet) > 0 && !typeSet[normalizeQuestionType(item.QuestionType)] {
			continue
		}
		if len(chapterSet) > 0 && !chapterSet[strings.ToLower(strings.TrimSpace(item.QuestionChapter))] {
			continue
		}
		result = append(result, item)
	}
	return result
}

func selectDailyQuestionCandidates(candidates []dailyQuestionCandidate, assignmentCounts map[int64]int64, strategy string, count int, seed string) (int64, []dailyQuestionCandidate) {
	byBank := make(map[int64][]dailyQuestionCandidate)
	for _, candidate := range candidates {
		byBank[candidate.Item.BankID] = append(byBank[candidate.Item.BankID], candidate)
	}
	bankIDs := make([]int64, 0, len(byBank))
	for bankID, items := range byBank {
		if len(items) > 0 {
			bankIDs = append(bankIDs, bankID)
		}
	}
	if len(bankIDs) == 0 {
		return 0, nil
	}
	sort.Slice(bankIDs, func(i, j int) bool {
		leftID, rightID := bankIDs[i], bankIDs[j]
		left, right := byBank[leftID], byBank[rightID]
		leftTier := dailyBankAvailabilityTier(left, count)
		rightTier := dailyBankAvailabilityTier(right, count)
		if leftTier != rightTier {
			return leftTier < rightTier
		}
		leftFresh := countDailyCandidateKind(left, func(item dailyQuestionCandidate) bool { return !item.Recent })
		rightFresh := countDailyCandidateKind(right, func(item dailyQuestionCandidate) bool { return !item.Recent })
		if leftTier == 1 && leftFresh != rightFresh {
			return leftFresh > rightFresh
		}
		if leftTier == 2 && len(left) != len(right) {
			return len(left) > len(right)
		}
		switch strategy {
		case dailyQuestionStrategyUnansweredFirst:
			leftPriority := countDailyCandidateKind(left, func(item dailyQuestionCandidate) bool { return item.Unanswered })
			rightPriority := countDailyCandidateKind(right, func(item dailyQuestionCandidate) bool { return item.Unanswered })
			if leftPriority != rightPriority {
				return leftPriority > rightPriority
			}
		case dailyQuestionStrategyWrongFirst:
			leftPriority := countDailyCandidateKind(left, func(item dailyQuestionCandidate) bool { return item.Wrong })
			rightPriority := countDailyCandidateKind(right, func(item dailyQuestionCandidate) bool { return item.Wrong })
			if leftPriority != rightPriority {
				return leftPriority > rightPriority
			}
		case dailyQuestionStrategyBalanced:
			if assignmentCounts[leftID] != assignmentCounts[rightID] {
				return assignmentCounts[leftID] < assignmentCounts[rightID]
			}
		}
		leftScore := stableDailyQuestionScore(seed, strategy, leftID)
		rightScore := stableDailyQuestionScore(seed, strategy, rightID)
		if leftScore != rightScore {
			return leftScore < rightScore
		}
		return leftID < rightID
	})
	selectedBankID := bankIDs[0]
	items := append([]dailyQuestionCandidate(nil), byBank[selectedBankID]...)
	sort.Slice(items, func(i, j int) bool {
		left, right := items[i], items[j]
		if left.Recent != right.Recent {
			return !left.Recent
		}
		leftPriority := dailyCandidatePriority(left, strategy)
		rightPriority := dailyCandidatePriority(right, strategy)
		if leftPriority != rightPriority {
			return leftPriority < rightPriority
		}
		leftScore := stableDailyQuestionScore(seed, strategy, left.Item.ID)
		rightScore := stableDailyQuestionScore(seed, strategy, right.Item.ID)
		if leftScore != rightScore {
			return leftScore < rightScore
		}
		return left.Item.ID < right.Item.ID
	})
	if count > len(items) {
		count = len(items)
	}
	return selectedBankID, items[:count]
}

func dailyBankAvailabilityTier(items []dailyQuestionCandidate, count int) int {
	nonRecent := countDailyCandidateKind(items, func(item dailyQuestionCandidate) bool { return !item.Recent })
	if nonRecent >= count {
		return 0
	}
	if len(items) >= count {
		return 1
	}
	return 2
}

func countDailyCandidateKind(items []dailyQuestionCandidate, predicate func(dailyQuestionCandidate) bool) int {
	count := 0
	for _, item := range items {
		if predicate(item) {
			count++
		}
	}
	return count
}

func dailyCandidatePriority(candidate dailyQuestionCandidate, strategy string) int {
	switch strategy {
	case dailyQuestionStrategyUnansweredFirst:
		if candidate.Unanswered {
			return 0
		}
		if candidate.Wrong {
			return 1
		}
		return 2
	case dailyQuestionStrategyWrongFirst:
		if candidate.Wrong {
			return 0
		}
		if candidate.Unanswered {
			return 1
		}
		return 2
	default:
		return 0
	}
}

func stableDailyQuestionScore(seed, strategy string, value int64) uint64 {
	hasher := fnv.New64a()
	_, _ = fmt.Fprintf(hasher, "%s:%s:%d", seed, strategy, value)
	return hasher.Sum64()
}

func decodeJSONList(raw string, target any) error {
	value := strings.TrimSpace(raw)
	if value == "" {
		value = "[]"
	}
	return json.Unmarshal([]byte(value), target)
}

func decodeInt64List(raw string) []int64 {
	var result []int64
	if err := decodeJSONList(raw, &result); err != nil {
		return []int64{}
	}
	return orderedUniquePositiveInt64s(result)
}

func orderedUniquePositiveInt64s(values []int64) []int64 {
	seen := make(map[int64]bool, len(values))
	result := make([]int64, 0, len(values))
	for _, value := range values {
		if value <= 0 || seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	return result
}

func uniquePositiveInt64s(values []int64) []int64 {
	result := orderedUniquePositiveInt64s(values)
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func containsInt64(values []int64, wanted int64) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func orderCompletedQuestionIDs(questionIDs, completedIDs []int64) []int64 {
	completedSet := make(map[int64]bool, len(completedIDs))
	for _, questionID := range completedIDs {
		completedSet[questionID] = true
	}
	result := make([]int64, 0, len(completedIDs))
	for _, questionID := range questionIDs {
		if completedSet[questionID] {
			result = append(result, questionID)
		}
	}
	return result
}

func nonNilInt64s(values []int64) []int64 {
	if values == nil {
		return []int64{}
	}
	return values
}

func nonNilInts(values []int) []int {
	if values == nil {
		return []int{}
	}
	return values
}

func nonNilStrings(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func nonNilQuestions(values []dto.BankQuestionVO) []dto.BankQuestionVO {
	if values == nil {
		return []dto.BankQuestionVO{}
	}
	return values
}
