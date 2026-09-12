package dto

type LoginRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname" binding:"required"`
}

type LoginResponse struct {
	Token     string      `json:"token"`
	ExpiresIn int64       `json:"expiresIn"`
	User      LoginUserVO `json:"user"`
}

type LoginUserVO struct {
	ID          int64    `json:"id"`
	Account     string   `json:"account"`
	Name        string   `json:"name"`
	Nickname    string   `json:"nickname"`
	Avatar      string   `json:"avatar"`
	AvatarURL   string   `json:"avatarUrl"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}
