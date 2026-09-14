package service

import (
	"errors"
	"sort"
	"strings"
	"unicode"

	"gorm.io/gorm"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

type GradingRuleService struct{}

var DefaultGradingRuleService = &GradingRuleService{}

type appliedGradingRule struct {
	ID          int64
	Name        string
	Instruction string
	Priority    int
	BuiltIn     bool
	Specificity int
}

type gradingRuleContext struct {
	SubjectName  string
	BankName     string
	QuestionType string
	QuestionText string
	MaxScore     float64
}

func (s *GradingRuleService) List(userID int64) ([]dto.GradingRuleVO, error) {
	var rules []model.GradingRule
	if err := repository.DB.
		Where("owner_user_id = ? OR built_in = ?", userID, true).
		Order("built_in DESC, priority DESC, updated_at DESC, id DESC").
		Find(&rules).Error; err != nil {
		return nil, err
	}

	result := make([]dto.GradingRuleVO, 0, len(rules))
	for _, rule := range rules {
		result = append(result, toGradingRuleVO(rule))
	}
	return result, nil
}

func (s *GradingRuleService) Create(userID int64, req dto.SaveGradingRuleRequest) (*dto.GradingRuleVO, error) {
	rule, err := buildCustomGradingRule(userID, req)
	if err != nil {
		return nil, err
	}
	if err := repository.DB.Create(&rule).Error; err != nil {
		return nil, err
	}
	result := toGradingRuleVO(rule)
	return &result, nil
}

func (s *GradingRuleService) Update(userID int64, ruleID int64, req dto.SaveGradingRuleRequest) (*dto.GradingRuleVO, error) {
	var existing model.GradingRule
	if err := repository.DB.First(&existing, ruleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("阅卷规则不存在")
		}
		return nil, err
	}
	if err := ensureGradingRuleMutationAccess(userID, existing); err != nil {
		return nil, err
	}

	next, err := buildCustomGradingRule(userID, req)
	if err != nil {
		return nil, err
	}
	updates := map[string]interface{}{
		"name":             next.Name,
		"description":      next.Description,
		"subject_pattern":  next.SubjectPattern,
		"bank_pattern":     next.BankPattern,
		"question_type":    next.QuestionType,
		"question_pattern": next.QuestionPattern,
		"min_full_score":   next.MinFullScore,
		"max_full_score":   next.MaxFullScore,
		"priority":         next.Priority,
		"instruction":      next.Instruction,
		"enabled":          next.Enabled,
	}
	if err := repository.DB.Model(&existing).Updates(updates).Error; err != nil {
		return nil, err
	}
	if err := repository.DB.First(&existing, ruleID).Error; err != nil {
		return nil, err
	}
	result := toGradingRuleVO(existing)
	return &result, nil
}

func (s *GradingRuleService) Delete(userID int64, ruleID int64) error {
	var existing model.GradingRule
	if err := repository.DB.First(&existing, ruleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("阅卷规则不存在")
		}
		return err
	}
	if err := ensureGradingRuleMutationAccess(userID, existing); err != nil {
		return err
	}
	return repository.DB.Delete(&existing).Error
}

func ensureGradingRuleMutationAccess(userID int64, rule model.GradingRule) error {
	if rule.BuiltIn {
		if err := ensureSystemAdmin(userID); err != nil {
			return errors.New("仅管理员可以修改默认阅卷规则")
		}
		return nil
	}
	if rule.OwnerUserID != userID {
		return errors.New("无权修改该阅卷规则")
	}
	return nil
}

func buildCustomGradingRule(userID int64, req dto.SaveGradingRuleRequest) (model.GradingRule, error) {
	name := strings.TrimSpace(req.Name)
	instruction := strings.TrimSpace(req.Instruction)
	questionType := normalizeQuestionType(req.QuestionType)
	if strings.TrimSpace(req.QuestionType) == "" || strings.EqualFold(strings.TrimSpace(req.QuestionType), "any") {
		questionType = "any"
	}
	if name == "" {
		return model.GradingRule{}, errors.New("请输入规则名称")
	}
	if len([]rune(name)) > 128 {
		return model.GradingRule{}, errors.New("规则名称不能超过 128 个字符")
	}
	if instruction == "" {
		return model.GradingRule{}, errors.New("请输入评分规则")
	}
	if len([]rune(instruction)) > 8000 {
		return model.GradingRule{}, errors.New("评分规则不能超过 8000 个字符")
	}
	if !isSupportedGradingRuleType(questionType) {
		return model.GradingRule{}, errors.New("不支持的题型")
	}
	if req.MinFullScore < 0 || req.MaxFullScore < 0 {
		return model.GradingRule{}, errors.New("满分范围不能小于 0")
	}
	if req.MaxFullScore > 0 && req.MinFullScore > req.MaxFullScore {
		return model.GradingRule{}, errors.New("最低满分不能大于最高满分")
	}
	if req.Priority < -1000 || req.Priority > 1000 {
		return model.GradingRule{}, errors.New("优先级必须在 -1000 到 1000 之间")
	}

	return model.GradingRule{
		OwnerUserID:     userID,
		Name:            name,
		Description:     truncateRunes(strings.TrimSpace(req.Description), 512),
		SubjectPattern:  truncateRunes(strings.TrimSpace(req.SubjectPattern), 128),
		BankPattern:     truncateRunes(strings.TrimSpace(req.BankPattern), 128),
		QuestionType:    questionType,
		QuestionPattern: truncateRunes(strings.TrimSpace(req.QuestionPattern), 512),
		MinFullScore:    roundPaperScore(req.MinFullScore),
		MaxFullScore:    roundPaperScore(req.MaxFullScore),
		Priority:        req.Priority,
		Instruction:     instruction,
		Enabled:         req.Enabled,
		BuiltIn:         false,
	}, nil
}

func isSupportedGradingRuleType(questionType string) bool {
	switch questionType {
	case "any", "single", "multi", "judge", "blank", "open":
		return true
	default:
		return false
	}
}

func toGradingRuleVO(rule model.GradingRule) dto.GradingRuleVO {
	return dto.GradingRuleVO{
		ID:              rule.ID,
		Name:            rule.Name,
		Description:     rule.Description,
		SubjectPattern:  rule.SubjectPattern,
		BankPattern:     rule.BankPattern,
		QuestionType:    rule.QuestionType,
		QuestionPattern: rule.QuestionPattern,
		MinFullScore:    roundPaperScore(rule.MinFullScore),
		MaxFullScore:    roundPaperScore(rule.MaxFullScore),
		Priority:        rule.Priority,
		Instruction:     rule.Instruction,
		Enabled:         rule.Enabled,
		BuiltIn:         rule.BuiltIn,
		CreatedAt:       rule.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:       rule.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

func loadGradingRulesForBank(bank *model.QuestionBank) ([]model.GradingRule, string, error) {
	if bank == nil {
		return nil, "", errors.New("题库不存在")
	}
	rules, err := loadGradingRulesForOwner(bank.OwnerUserID)
	if err != nil {
		return nil, "", err
	}

	subjectName := ""
	if bank.SubjectID > 0 {
		var subject model.CourseSubject
		if err := repository.DB.Where("id = ?", bank.SubjectID).First(&subject).Error; err == nil {
			subjectName = strings.TrimSpace(subject.Name)
		}
	}
	if subjectName == "" {
		subjectName = strings.TrimSpace(bank.Name)
	}
	return rules, subjectName, nil
}

func loadGradingRulesForOwner(ownerUserID int64) ([]model.GradingRule, error) {
	var rules []model.GradingRule
	if err := repository.DB.
		Where("enabled = ? AND (built_in = ? OR owner_user_id = ?)", true, true, ownerUserID).
		Find(&rules).Error; err != nil {
		return nil, err
	}
	return rules, nil
}

func matchGradingRules(rules []model.GradingRule, context gradingRuleContext) []appliedGradingRule {
	matches := make([]appliedGradingRule, 0)
	for _, rule := range rules {
		if !rule.Enabled || !gradingRuleMatches(rule, context) {
			continue
		}
		matches = append(matches, appliedGradingRule{
			ID:          rule.ID,
			Name:        rule.Name,
			Instruction: strings.TrimSpace(rule.Instruction),
			Priority:    rule.Priority,
			BuiltIn:     rule.BuiltIn,
			Specificity: gradingRuleSpecificity(rule),
		})
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].Priority != matches[j].Priority {
			return matches[i].Priority > matches[j].Priority
		}
		if matches[i].Specificity != matches[j].Specificity {
			return matches[i].Specificity > matches[j].Specificity
		}
		if matches[i].BuiltIn != matches[j].BuiltIn {
			return !matches[i].BuiltIn
		}
		return matches[i].ID < matches[j].ID
	})
	if len(matches) > 6 {
		matches = matches[:6]
	}
	return matches
}

func gradingRuleMatches(rule model.GradingRule, context gradingRuleContext) bool {
	ruleType := strings.TrimSpace(strings.ToLower(rule.QuestionType))
	if ruleType != "" && ruleType != "any" && normalizeQuestionType(context.QuestionType) != ruleType {
		return false
	}
	if !containsAnyPattern(context.SubjectName, rule.SubjectPattern) {
		return false
	}
	if !containsAnyPattern(context.BankName, rule.BankPattern) {
		return false
	}
	if !containsAnyPattern(context.QuestionText, rule.QuestionPattern) {
		return false
	}
	if rule.MinFullScore > 0 && context.MaxScore+0.001 < rule.MinFullScore {
		return false
	}
	if rule.MaxFullScore > 0 && context.MaxScore-0.001 > rule.MaxFullScore {
		return false
	}
	return true
}

func containsAnyPattern(value string, pattern string) bool {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return true
	}
	normalizedValue := strings.ToLower(strings.TrimSpace(value))
	for _, token := range strings.FieldsFunc(pattern, func(r rune) bool {
		return r == '|' || r == ',' || r == '，' || r == ';' || r == '；' || unicode.IsSpace(r)
	}) {
		token = strings.ToLower(strings.TrimSpace(token))
		if token != "" && strings.Contains(normalizedValue, token) {
			return true
		}
	}
	return false
}

func gradingRuleSpecificity(rule model.GradingRule) int {
	score := 0
	if strings.TrimSpace(rule.SubjectPattern) != "" {
		score += 4
	}
	if strings.TrimSpace(rule.BankPattern) != "" {
		score += 4
	}
	if strings.TrimSpace(rule.QuestionType) != "" && !strings.EqualFold(strings.TrimSpace(rule.QuestionType), "any") {
		score += 2
	}
	if strings.TrimSpace(rule.QuestionPattern) != "" {
		score += 3
	}
	if rule.MinFullScore > 0 || rule.MaxFullScore > 0 {
		score += 2
	}
	return score
}

func appliedGradingRuleVOs(rules []appliedGradingRule) []dto.AppliedGradingRuleVO {
	result := make([]dto.AppliedGradingRuleVO, 0, len(rules))
	for _, rule := range rules {
		result = append(result, dto.AppliedGradingRuleVO{
			ID:       rule.ID,
			Name:     rule.Name,
			BuiltIn:  rule.BuiltIn,
			Priority: rule.Priority,
		})
	}
	return result
}
