package service

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gorm.io/gorm/clause"

	"bigo-backend-go/internal/model"
	"bigo-backend-go/internal/model/dto"
	"bigo-backend-go/internal/repository"
)

const ShortcutActionToggleTranslator = "translator.toggle"

type shortcutDefinition struct {
	Action      string
	Label       string
	Description string
	Default     string
}

var shortcutDefinitions = []shortcutDefinition{
	{
		Action:      ShortcutActionToggleTranslator,
		Label:       "打开 / 关闭单词翻译",
		Description: "在任意页面快速切换顶部查词翻译窗口。",
		Default:     "Alt+T",
	},
}

var (
	shortcutFunctionKeyPattern = regexp.MustCompile(`^F(?:[1-9]|1[0-2])$`)
	unsafeShortcutSet          = map[string]struct{}{
		"Ctrl+A":       {},
		"Ctrl+C":       {},
		"Ctrl+F":       {},
		"Ctrl+K":       {},
		"Ctrl+L":       {},
		"Ctrl+N":       {},
		"Ctrl+O":       {},
		"Ctrl+P":       {},
		"Ctrl+R":       {},
		"Ctrl+S":       {},
		"Ctrl+T":       {},
		"Ctrl+V":       {},
		"Ctrl+W":       {},
		"Ctrl+X":       {},
		"Ctrl+Y":       {},
		"Ctrl+Z":       {},
		"Ctrl+Shift+T": {},
		"Ctrl+Shift+W": {},
		"Ctrl+Shift+Z": {},
		"Alt+F4":       {},
		"Meta+A":       {},
		"Meta+C":       {},
		"Meta+F":       {},
		"Meta+K":       {},
		"Meta+L":       {},
		"Meta+N":       {},
		"Meta+O":       {},
		"Meta+P":       {},
		"Meta+Q":       {},
		"Meta+R":       {},
		"Meta+S":       {},
		"Meta+T":       {},
		"Meta+V":       {},
		"Meta+W":       {},
		"Meta+X":       {},
		"Meta+Z":       {},
		"Meta+Shift+T": {},
		"Meta+Shift+W": {},
		"Meta+Shift+Z": {},
	}
)

type ShortcutSettingsService struct{}

var DefaultShortcutSettingsService = &ShortcutSettingsService{}

func (s *ShortcutSettingsService) Get() (*dto.ShortcutSettingsVO, error) {
	var stored []model.SystemShortcutSetting
	if err := repository.DB.Find(&stored).Error; err != nil {
		return nil, err
	}
	values := make(map[string]string, len(stored))
	for _, item := range stored {
		values[item.Action] = item.Shortcut
	}
	return shortcutSettingsVO(values), nil
}

func (s *ShortcutSettingsService) GetAdmin(userID int64) (*dto.ShortcutSettingsVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	return s.Get()
}

func (s *ShortcutSettingsService) Save(
	userID int64,
	req dto.SaveShortcutSettingsRequest,
) (*dto.ShortcutSettingsVO, error) {
	if err := ensureSystemAdmin(userID); err != nil {
		return nil, err
	}
	if len(req.Bindings) == 0 {
		return nil, errors.New("请至少配置一个快捷键")
	}

	known := make(map[string]shortcutDefinition, len(shortcutDefinitions))
	for _, definition := range shortcutDefinitions {
		known[definition.Action] = definition
	}

	normalized := make(map[string]string, len(req.Bindings))
	used := make(map[string]string, len(req.Bindings))
	for _, binding := range req.Bindings {
		action := strings.TrimSpace(binding.Action)
		definition, ok := known[action]
		if !ok {
			return nil, fmt.Errorf("不支持的快捷键动作：%s", action)
		}
		if _, exists := normalized[action]; exists {
			return nil, fmt.Errorf("快捷键动作重复：%s", definition.Label)
		}
		shortcut, err := normalizeShortcut(binding.Shortcut)
		if err != nil {
			return nil, fmt.Errorf("%s：%w", definition.Label, err)
		}
		if previousAction, exists := used[shortcut]; exists && previousAction != action {
			return nil, fmt.Errorf("快捷键 %s 已被其他动作使用", shortcut)
		}
		normalized[action] = shortcut
		used[shortcut] = action
	}

	rows := make([]model.SystemShortcutSetting, 0, len(normalized))
	for action, shortcut := range normalized {
		rows = append(rows, model.SystemShortcutSetting{Action: action, Shortcut: shortcut})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Action < rows[j].Action })
	if err := repository.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "action"}},
		DoUpdates: clause.AssignmentColumns([]string{"shortcut", "updated_at"}),
	}).Create(&rows).Error; err != nil {
		return nil, err
	}
	return s.Get()
}

func normalizeShortcut(value string) (string, error) {
	parts := strings.Split(value, "+")
	modifiers := map[string]bool{}
	primary := ""
	for _, rawPart := range parts {
		part := strings.TrimSpace(rawPart)
		if part == "" {
			return "", errors.New("快捷键格式不正确")
		}
		switch strings.ToLower(part) {
		case "ctrl", "control":
			modifiers["Ctrl"] = true
		case "alt", "option":
			modifiers["Alt"] = true
		case "shift":
			modifiers["Shift"] = true
		case "meta", "cmd", "command":
			modifiers["Meta"] = true
		default:
			if primary != "" {
				return "", errors.New("只能包含一个主按键")
			}
			primary = strings.ToUpper(part)
		}
	}
	if !modifiers["Ctrl"] && !modifiers["Alt"] && !modifiers["Meta"] {
		return "", errors.New("至少需要 Ctrl、Alt 或 Meta 中的一个修饰键，Shift 只能作为附加键")
	}
	if !isAllowedShortcutPrimary(primary) {
		return "", errors.New("主按键仅支持字母、数字或 F1-F12")
	}

	canonical := make([]string, 0, len(modifiers)+1)
	for _, modifier := range []string{"Ctrl", "Alt", "Meta", "Shift"} {
		if modifiers[modifier] {
			canonical = append(canonical, modifier)
		}
	}
	canonical = append(canonical, primary)
	result := strings.Join(canonical, "+")
	if _, unsafe := unsafeShortcutSet[result]; unsafe {
		return "", errors.New("该组合键属于浏览器或系统常用快捷键，请换一个")
	}
	return result, nil
}

func isAllowedShortcutPrimary(value string) bool {
	if len(value) == 1 {
		return (value[0] >= 'A' && value[0] <= 'Z') || (value[0] >= '0' && value[0] <= '9')
	}
	return shortcutFunctionKeyPattern.MatchString(value)
}

func shortcutSettingsVO(values map[string]string) *dto.ShortcutSettingsVO {
	items := make([]dto.ShortcutBindingVO, 0, len(shortcutDefinitions))
	for _, definition := range shortcutDefinitions {
		shortcut := definition.Default
		source := "default"
		if stored := strings.TrimSpace(values[definition.Action]); stored != "" {
			if normalized, err := normalizeShortcut(stored); err == nil {
				shortcut = normalized
				source = "database"
			}
		}
		items = append(items, dto.ShortcutBindingVO{
			Action:          definition.Action,
			Label:           definition.Label,
			Description:     definition.Description,
			Shortcut:        shortcut,
			DefaultShortcut: definition.Default,
			Source:          source,
		})
	}
	return &dto.ShortcutSettingsVO{Bindings: items}
}
