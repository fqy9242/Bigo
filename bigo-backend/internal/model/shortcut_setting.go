package model

// SystemShortcutSetting stores one globally configured keyboard shortcut.
// Action is a stable machine-readable capability key so more shortcuts can be
// added without changing the storage shape.
type SystemShortcutSetting struct {
	BaseEntity
	ID       int64  `gorm:"primaryKey" json:"id"`
	Action   string `gorm:"column:action;type:varchar(64);not null;uniqueIndex" json:"action"`
	Shortcut string `gorm:"column:shortcut;type:varchar(64);not null" json:"shortcut"`
}

func (SystemShortcutSetting) TableName() string {
	return "system_shortcut_setting"
}
