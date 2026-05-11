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
	ID        int64    `json:"id"`
	Account   string   `json:"account"`
	Nickname  string   `json:"nickname"`
	AvatarUrl string   `json:"avatarUrl"`
	Roles     []string `json:"roles"`
}
