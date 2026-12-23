package service

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

type HomeCountdownService struct{}

var DefaultHomeCountdownService = &HomeCountdownService{}

func defaultHomeCountdown() *dto.HomeCountdownVO {
	return &dto.HomeCountdownVO{Title: "考研", Quotes: []string{}, TimeZone: "Asia/Shanghai"}
}

func (s *HomeCountdownService) Get(userID int64) (*dto.HomeCountdownVO, error) {
	if userID <= 0 {
		return nil, errors.New("请先登录")
	}
	var item model.UserHomeCountdown
	if err := repository.DB.Where("user_id = ?", userID).First(&item).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return defaultHomeCountdown(), nil
		}
		return nil, err
	}
	return homeCountdownVO(item), nil
}

func (s *HomeCountdownService) Save(userID int64, req dto.SaveHomeCountdownRequest) (*dto.HomeCountdownVO, error) {
	item, err := buildHomeCountdown(userID, req)
	if err != nil {
		return nil, err
	}
	err = repository.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"enabled", "title", "target_date", "quotes_json", "updated_at", "deleted_at"}),
	}).Create(&item).Error
	if err != nil {
		return nil, err
	}
	return homeCountdownVO(item), nil
}

func (s *HomeCountdownService) Reset(userID int64) (*dto.HomeCountdownVO, error) {
	if userID <= 0 {
		return nil, errors.New("请先登录")
	}
	if err := repository.DB.Unscoped().Where("user_id = ?", userID).Delete(&model.UserHomeCountdown{}).Error; err != nil {
		return nil, err
	}
	return defaultHomeCountdown(), nil
}

func buildHomeCountdown(userID int64, req dto.SaveHomeCountdownRequest) (model.UserHomeCountdown, error) {
	if userID <= 0 {
		return model.UserHomeCountdown{}, errors.New("请先登录")
	}
	if req.Enabled == nil {
		return model.UserHomeCountdown{}, errors.New("请选择是否显示倒计时")
	}
	title := strings.TrimSpace(req.Title)
	date := strings.TrimSpace(req.TargetDate)
	if *req.Enabled && title == "" {
		return model.UserHomeCountdown{}, errors.New("请输入目标名称")
	}
	if len([]rune(title)) > 60 {
		return model.UserHomeCountdown{}, errors.New("目标名称不能超过60个字符")
	}
	if title == "" {
		title = "考研"
	}
	if *req.Enabled && date == "" {
		return model.UserHomeCountdown{}, errors.New("请选择目标日期")
	}
	if date != "" {
		parsed, err := time.Parse("2006-01-02", date)
		if err != nil || parsed.Year() < 1900 || parsed.Format("2006-01-02") != date {
			return model.UserHomeCountdown{}, errors.New("目标日期格式须为有效的YYYY-MM-DD，年份不小于1900")
		}
	}
	if len(req.Quotes) > 12 {
		return model.UserHomeCountdown{}, errors.New("最多设置12条激励语")
	}
	quotes := make([]string, 0, len(req.Quotes))
	seen := map[string]bool{}
	for _, raw := range req.Quotes {
		quote := strings.TrimSpace(raw)
		if len([]rune(quote)) > 160 {
			return model.UserHomeCountdown{}, errors.New("每条激励语不能超过160个字符")
		}
		if quote != "" && !seen[quote] {
			quotes = append(quotes, quote)
			seen[quote] = true
		}
	}
	data, err := json.Marshal(quotes)
	if err != nil {
		return model.UserHomeCountdown{}, err
	}
	return model.UserHomeCountdown{UserID: userID, Enabled: *req.Enabled, Title: title, TargetDate: date, QuotesJSON: string(data)}, nil
}

func homeCountdownVO(item model.UserHomeCountdown) *dto.HomeCountdownVO {
	quotes := []string{}
	if err := json.Unmarshal([]byte(item.QuotesJSON), &quotes); err != nil || quotes == nil {
		quotes = []string{}
	}
	return &dto.HomeCountdownVO{Configured: true, Enabled: item.Enabled, Title: item.Title, TargetDate: item.TargetDate, Quotes: quotes, TimeZone: "Asia/Shanghai"}
}
