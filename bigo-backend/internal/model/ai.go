package model

// AiChatSession 对应 ai_chat_session 表
type AiChatSession struct {
	BaseEntity
	ID            int64   `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID        int64   `gorm:"column:user_id;not null;index;uniqueIndex:uk_ai_chat_scope,priority:1" json:"userId"`
	Title         string  `gorm:"column:title;type:varchar(128);not null" json:"title"`
	ContextBankID *int64  `gorm:"column:context_bank_id;index" json:"contextBankId"`
	ScopeType     string  `gorm:"column:scope_type;type:varchar(16);uniqueIndex:uk_ai_chat_scope,priority:2" json:"scopeType"`
	ScopeKey      *string `gorm:"column:scope_key;type:varchar(128);uniqueIndex:uk_ai_chat_scope,priority:3" json:"scopeKey"`
}

func (AiChatSession) TableName() string {
	return "ai_chat_session"
}

// ChatRoleEnum type for role_type
type ChatRoleEnum string

const (
	RoleSystem    ChatRoleEnum = "SYSTEM"
	RoleUser      ChatRoleEnum = "USER"
	RoleAssistant ChatRoleEnum = "ASSISTANT"
)

// AiChatMessage 对应 ai_chat_message 表
type AiChatMessage struct {
	BaseEntity
	ID        int64        `gorm:"primaryKey;autoIncrement" json:"id"`
	SessionID int64        `gorm:"column:session_id;not null;index" json:"sessionId"`
	RoleType  ChatRoleEnum `gorm:"column:role_type;type:varchar(16);not null" json:"roleType"`
	Content   string       `gorm:"column:content;type:text;not null" json:"content"`
	ImageURL  string       `gorm:"column:image_url;type:varchar(255)" json:"imageUrl"`
}

func (AiChatMessage) TableName() string {
	return "ai_chat_message"
}
