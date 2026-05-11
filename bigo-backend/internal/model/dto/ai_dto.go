package dto

type AiChatRequest struct {
	SessionID *int64 `json:"sessionId"`
	Message   string `json:"message" binding:"required"`
}

type AiChatResponse struct {
	SessionID int64  `json:"sessionId"`
	Reply     string `json:"reply"`
}

type AiChatMessageVO struct {
	ID        int64  `json:"id"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
}

type AiChatSessionVO struct {
	SessionID int64             `json:"sessionId"`
	Title     string            `json:"title"`
	Messages  []AiChatMessageVO `json:"messages"`
	UpdatedAt string            `json:"updatedAt"`
}

type AiChatHistoryVO struct {
	Sessions []AiChatSessionVO `json:"sessions"`
	Total    int64             `json:"total"`
}
