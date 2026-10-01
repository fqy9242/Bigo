package service

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const (
	todoTitleLimit              = 200
	todoDescriptionLimit        = 10000
	todoReminderBatchSize       = 100
	todoReminderLeaseDuration   = 10 * time.Minute
	todoReminderRetryInterval   = 5 * time.Minute
	todoReminderErrorLimit      = 1000
	todoReminderWorkerScanEvery = time.Minute
)

var todoLocation = time.FixedZone("Asia/Shanghai", 8*60*60)

type TodoService struct {
	startOnce sync.Once
}

var DefaultTodoService = &TodoService{}

func (s *TodoService) List(userID int64, status string) ([]dto.TodoVO, error) {
	normalizedStatus := strings.ToLower(strings.TrimSpace(status))
	if normalizedStatus != "" && !validTodoStatus(normalizedStatus) {
		return nil, errors.New("待办状态不正确")
	}

	query := repository.DB.Where("user_id = ?", userID)
	if normalizedStatus != "" {
		query = query.Where("status = ?", normalizedStatus)
	}
	var items []model.TodoItem
	if err := query.
		Order("CASE status WHEN 'pending' THEN 0 WHEN 'completed' THEN 1 ELSE 2 END ASC").
		Order("due_at IS NULL ASC").
		Order("due_at ASC").
		Order("CASE priority WHEN 'high' THEN 0 WHEN 'medium' THEN 1 ELSE 2 END ASC").
		Order("created_at DESC, id DESC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	result := make([]dto.TodoVO, 0, len(items))
	for _, item := range items {
		result = append(result, todoVO(item))
	}
	return result, nil
}

func (s *TodoService) Create(userID int64, req dto.SaveTodoRequest) (*dto.TodoVO, error) {
	item, err := buildTodoItem(userID, req)
	if err != nil {
		return nil, err
	}
	if err := repository.DB.Create(&item).Error; err != nil {
		return nil, err
	}
	result := todoVO(item)
	return &result, nil
}

func (s *TodoService) Update(userID, todoID int64, req dto.SaveTodoRequest) (*dto.TodoVO, error) {
	item, err := s.ownedItem(userID, todoID)
	if err != nil {
		return nil, err
	}
	next, err := buildTodoItem(userID, req)
	if err != nil {
		return nil, err
	}
	reminderChanged := todoReminderChanged(*item, next)
	item.Title = next.Title
	item.Description = next.Description
	item.DueAt = next.DueAt
	item.Priority = next.Priority
	item.ReminderEnabled = next.ReminderEnabled
	item.ReminderAt = next.ReminderAt
	item.ReminderEmail = next.ReminderEmail
	if reminderChanged {
		resetTodoReminderDelivery(item)
	}
	if err := repository.DB.Save(item).Error; err != nil {
		return nil, err
	}
	result := todoVO(*item)
	return &result, nil
}

func (s *TodoService) UpdateStatus(userID, todoID int64, status string) (*dto.TodoVO, error) {
	normalized := strings.ToLower(strings.TrimSpace(status))
	if !validTodoStatus(normalized) {
		return nil, errors.New("待办状态不正确")
	}
	item, err := s.ownedItem(userID, todoID)
	if err != nil {
		return nil, err
	}
	item.Status = normalized
	now := time.Now()
	if normalized == model.TodoStatusCompleted {
		item.CompletedAt = &now
	} else {
		item.CompletedAt = nil
	}
	// Clearing a lease prevents a reminder that has not started sending yet
	// from surviving a completion/cancellation transition.
	if normalized != model.TodoStatusPending {
		item.ReminderClaimedAt = nil
	}
	if err := repository.DB.Save(item).Error; err != nil {
		return nil, err
	}
	result := todoVO(*item)
	return &result, nil
}

func (s *TodoService) Delete(userID, todoID int64) error {
	item, err := s.ownedItem(userID, todoID)
	if err != nil {
		return err
	}
	return repository.DB.Delete(item).Error
}

func (s *TodoService) ownedItem(userID, todoID int64) (*model.TodoItem, error) {
	var item model.TodoItem
	if err := repository.DB.Where("id = ? AND user_id = ?", todoID, userID).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("待办事项不存在")
		}
		return nil, err
	}
	return &item, nil
}

func buildTodoItem(userID int64, req dto.SaveTodoRequest) (model.TodoItem, error) {
	title := strings.TrimSpace(req.Title)
	description := strings.TrimSpace(req.Description)
	if title == "" {
		return model.TodoItem{}, errors.New("请输入待办标题")
	}
	if len([]rune(title)) > todoTitleLimit {
		return model.TodoItem{}, fmt.Errorf("待办标题不能超过 %d 个字符", todoTitleLimit)
	}
	if len([]rune(description)) > todoDescriptionLimit {
		return model.TodoItem{}, fmt.Errorf("待办备注不能超过 %d 个字符", todoDescriptionLimit)
	}

	priority := strings.ToLower(strings.TrimSpace(req.Priority))
	if priority == "" {
		priority = model.TodoPriorityMedium
	}
	if !validTodoPriority(priority) {
		return model.TodoItem{}, errors.New("待办优先级不正确")
	}

	dueAt, err := parseTodoOptionalTime(req.DueAt)
	if err != nil {
		return model.TodoItem{}, fmt.Errorf("截止时间格式不正确: %w", err)
	}
	reminderAt, err := parseTodoOptionalTime(req.ReminderAt)
	if err != nil {
		return model.TodoItem{}, fmt.Errorf("提醒时间格式不正确: %w", err)
	}
	reminderEmail := strings.TrimSpace(req.ReminderEmail)
	if req.ReminderEnabled {
		if reminderAt == nil {
			return model.TodoItem{}, errors.New("开启邮件提醒后必须选择提醒时间")
		}
		if !isValidEmail(reminderEmail) {
			return model.TodoItem{}, errors.New("开启邮件提醒后必须填写有效邮箱")
		}
	}
	if reminderEmail != "" && !isValidEmail(reminderEmail) {
		return model.TodoItem{}, errors.New("提醒邮箱格式不正确")
	}
	if dueAt != nil && reminderAt != nil && reminderAt.After(*dueAt) {
		return model.TodoItem{}, errors.New("提醒时间不能晚于截止时间")
	}

	return model.TodoItem{
		UserID:          userID,
		Title:           title,
		Description:     description,
		DueAt:           dueAt,
		Priority:        priority,
		Status:          model.TodoStatusPending,
		ReminderEnabled: req.ReminderEnabled,
		ReminderAt:      reminderAt,
		ReminderEmail:   reminderEmail,
	}, nil
}

func parseTodoOptionalTime(value string) (*time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}
	if parsed, err := time.Parse(time.RFC3339, trimmed); err == nil {
		normalized := parsed.In(todoLocation)
		return &normalized, nil
	}
	formats := []string{
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
	}
	for _, format := range formats {
		if parsed, err := time.ParseInLocation(format, trimmed, todoLocation); err == nil {
			return &parsed, nil
		}
	}
	if parsed, err := time.ParseInLocation("2006-01-02", trimmed, todoLocation); err == nil {
		endOfDay := time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 23, 59, 59, 0, todoLocation)
		return &endOfDay, nil
	}
	return nil, errors.New("请使用 YYYY-MM-DDTHH:mm 或 RFC3339 格式")
}

func validTodoPriority(value string) bool {
	return value == model.TodoPriorityLow || value == model.TodoPriorityMedium || value == model.TodoPriorityHigh
}

func validTodoStatus(value string) bool {
	return value == model.TodoStatusPending || value == model.TodoStatusCompleted || value == model.TodoStatusCancelled
}

func todoReminderChanged(current, next model.TodoItem) bool {
	return current.ReminderEnabled != next.ReminderEnabled ||
		!sameTodoTime(current.ReminderAt, next.ReminderAt) ||
		!strings.EqualFold(strings.TrimSpace(current.ReminderEmail), strings.TrimSpace(next.ReminderEmail))
}

func sameTodoTime(left, right *time.Time) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Equal(*right)
}

func resetTodoReminderDelivery(item *model.TodoItem) {
	item.ReminderSentAt = nil
	item.ReminderClaimedAt = nil
	item.ReminderLastAttemptAt = nil
	item.ReminderAttemptCount = 0
	item.ReminderLastError = ""
}

func todoVO(item model.TodoItem) dto.TodoVO {
	return dto.TodoVO{
		ID:              item.ID,
		Title:           item.Title,
		Description:     item.Description,
		DueAt:           formatTodoTime(item.DueAt),
		Priority:        item.Priority,
		Status:          item.Status,
		ReminderEnabled: item.ReminderEnabled,
		ReminderAt:      formatTodoTime(item.ReminderAt),
		ReminderEmail:   item.ReminderEmail,
		RemindedAt:      formatTodoTime(item.ReminderSentAt),
		CompletedAt:     formatTodoTime(item.CompletedAt),
		CreatedAt:       item.CreatedAt.In(todoLocation).Format(time.RFC3339),
		UpdatedAt:       item.UpdatedAt.In(todoLocation).Format(time.RFC3339),
	}
}

func formatTodoTime(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.In(todoLocation).Format(time.RFC3339)
	return &formatted
}

// StartReminderWorker scans on minute boundaries. A sync.Once guard keeps
// accidental duplicate starts in one process harmless.
func (s *TodoService) StartReminderWorker() {
	if s == nil {
		return
	}
	s.startOnce.Do(func() {
		go func() {
			for {
				now := time.Now().In(todoLocation)
				timer := time.NewTimer(nextTodoReminderScan(now).Sub(now))
				<-timer.C
				if !DefaultReminderService.currentConfig().Enabled() {
					continue
				}
				if err := s.SendDueReminders(time.Now().In(todoLocation)); err != nil {
					log.Printf("todo reminder scan failed: %v", err)
				}
			}
		}()
	})
}

func nextTodoReminderScan(now time.Time) time.Time {
	local := now.In(todoLocation)
	return local.Truncate(todoReminderWorkerScanEvery).Add(todoReminderWorkerScanEvery)
}

func (s *TodoService) SendDueReminders(now time.Time) error {
	if repository.DB == nil {
		return errors.New("数据库尚未初始化")
	}
	if !DefaultReminderService.currentConfig().Enabled() {
		return errors.New("邮件服务尚未配置")
	}
	now = now.In(todoLocation)
	leaseExpiredBefore := now.Add(-todoReminderLeaseDuration)
	retryBefore := now.Add(-todoReminderRetryInterval)

	var candidates []model.TodoItem
	if err := repository.DB.
		Where("status = ? AND reminder_enabled = ?", model.TodoStatusPending, true).
		Where("reminder_at IS NOT NULL AND reminder_at <= ?", now).
		Where("reminder_sent_at IS NULL").
		Where("reminder_email <> ''").
		Where("(reminder_claimed_at IS NULL OR reminder_claimed_at <= ?)", leaseExpiredBefore).
		Where("(reminder_last_attempt_at IS NULL OR reminder_last_attempt_at <= ?)", retryBefore).
		Order("reminder_at ASC, id ASC").
		Limit(todoReminderBatchSize).
		Find(&candidates).Error; err != nil {
		return err
	}

	var deliveryErrors []error
	for _, candidate := range candidates {
		claimed, err := claimTodoReminder(candidate.ID, now, leaseExpiredBefore, retryBefore)
		if err != nil {
			deliveryErrors = append(deliveryErrors, err)
			continue
		}
		if !claimed {
			continue
		}
		var current model.TodoItem
		if err := repository.DB.First(&current, candidate.ID).Error; err != nil {
			releaseTodoReminderClaim(candidate.ID, err)
			deliveryErrors = append(deliveryErrors, err)
			continue
		}
		if current.Status != model.TodoStatusPending || !current.ReminderEnabled || current.ReminderSentAt != nil {
			releaseTodoReminderClaim(current.ID, nil)
			continue
		}
		if err := sendTodoReminder(current); err != nil {
			releaseTodoReminderClaim(current.ID, err)
			deliveryErrors = append(deliveryErrors, fmt.Errorf("待办 %d 邮件发送失败: %w", current.ID, err))
			continue
		}
		if err := repository.DB.Model(&model.TodoItem{}).
			Where("id = ? AND reminder_sent_at IS NULL", current.ID).
			Updates(map[string]interface{}{
				"reminder_sent_at":    now,
				"reminder_claimed_at": nil,
				"reminder_last_error": "",
			}).Error; err != nil {
			deliveryErrors = append(deliveryErrors, fmt.Errorf("待办 %d 邮件状态保存失败: %w", current.ID, err))
		}
	}
	return errors.Join(deliveryErrors...)
}

func claimTodoReminder(todoID int64, now, leaseExpiredBefore, retryBefore time.Time) (bool, error) {
	result := repository.DB.Model(&model.TodoItem{}).
		Where("id = ?", todoID).
		Where("status = ? AND reminder_enabled = ?", model.TodoStatusPending, true).
		Where("reminder_at IS NOT NULL AND reminder_at <= ?", now).
		Where("reminder_sent_at IS NULL").
		Where("(reminder_claimed_at IS NULL OR reminder_claimed_at <= ?)", leaseExpiredBefore).
		Where("(reminder_last_attempt_at IS NULL OR reminder_last_attempt_at <= ?)", retryBefore).
		Updates(map[string]interface{}{
			"reminder_claimed_at":      now,
			"reminder_last_attempt_at": now,
			"reminder_attempt_count":   gorm.Expr("reminder_attempt_count + 1"),
		})
	return result.RowsAffected == 1, result.Error
}

func releaseTodoReminderClaim(todoID int64, deliveryErr error) {
	errorMessage := ""
	if deliveryErr != nil {
		errorMessage = truncateTodoRunes(deliveryErr.Error(), todoReminderErrorLimit)
	}
	if err := repository.DB.Model(&model.TodoItem{}).
		Where("id = ? AND reminder_sent_at IS NULL", todoID).
		Updates(map[string]interface{}{
			"reminder_claimed_at": nil,
			"reminder_last_error": errorMessage,
		}).Error; err != nil {
		log.Printf("todo reminder claim release failed for todo %d: %v", todoID, err)
	}
}

func sendTodoReminder(item model.TodoItem) error {
	dueText := "未设置截止时间"
	if item.DueAt != nil {
		dueText = item.DueAt.In(todoLocation).Format("2006-01-02 15:04")
	}
	priorityText := map[string]string{
		model.TodoPriorityHigh:   "高",
		model.TodoPriorityMedium: "中",
		model.TodoPriorityLow:    "低",
	}[item.Priority]
	lines := []string{
		"你的待办事项即将到期：",
		"",
		"标题：" + item.Title,
		"截止时间：" + dueText,
		"优先级：" + priorityText,
	}
	if strings.TrimSpace(item.Description) != "" {
		lines = append(lines, "", "备注：", item.Description)
	}
	lines = append(lines, "", "登录 Bigo 首页即可完成或调整这项待办。")
	return DefaultReminderService.SendMessage(
		item.ReminderEmail,
		"[Bigo] 待办提醒："+truncateTodoRunes(item.Title, 80),
		strings.Join(lines, "\n"),
	)
}

func truncateTodoRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}
