package dto

type AiChatRequest struct {
	SessionID     *int64 `json:"sessionId"`
	ContextBankID *int64 `json:"contextBankId"`
	Message       string `json:"message"`
	ImageURL      string `json:"imageUrl"`
	Context       string `json:"context"`
}

type AiChatResponse struct {
	SessionID int64  `json:"sessionId"`
	Title     string `json:"title"`
	ScopeType string `json:"scopeType"`
	ScopeKey  string `json:"scopeKey"`
	Reply     string `json:"reply"`
}

type AiChatMessageVO struct {
	ID        int64  `json:"id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	ImageURL  string `json:"imageUrl"`
	CreatedAt string `json:"createdAt"`
}

type AiChatSessionVO struct {
	SessionID     int64             `json:"sessionId"`
	Title         string            `json:"title"`
	ScopeType     string            `json:"scopeType"`
	ScopeKey      string            `json:"scopeKey"`
	ContextBankID *int64            `json:"contextBankId"`
	Messages      []AiChatMessageVO `json:"messages"`
	UpdatedAt     string            `json:"updatedAt"`
}

type AiChatHistoryVO struct {
	Sessions []AiChatSessionVO `json:"sessions"`
	Total    int64             `json:"total"`
}
