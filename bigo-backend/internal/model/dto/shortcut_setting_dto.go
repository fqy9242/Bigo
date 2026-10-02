package dto

type ShortcutBindingVO struct {
	Action          string `json:"action"`
	Label           string `json:"label"`
	Description     string `json:"description"`
	Shortcut        string `json:"shortcut"`
	DefaultShortcut string `json:"defaultShortcut"`
	Source          string `json:"source"`
}

type ShortcutSettingsVO struct {
	Bindings []ShortcutBindingVO `json:"bindings"`
}

type SaveShortcutBindingRequest struct {
	Action   string `json:"action" binding:"required"`
	Shortcut string `json:"shortcut" binding:"required"`
}

type SaveShortcutSettingsRequest struct {
	Bindings []SaveShortcutBindingRequest `json:"bindings" binding:"required"`
}
