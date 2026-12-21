package dto

type RecoveryCodeRequest struct {
	Account         string `json:"account"`
	Email           string `json:"email"`
	CurrentPassword string `json:"currentPassword"`
}
type ConfirmRecoveryRequest struct {
	ChallengeID     string `json:"challengeId"`
	Code            string `json:"code"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
}
type RecoveryCodeVO struct {
	ChallengeID string `json:"challengeId"`
	ExpiresIn   int    `json:"expiresIn"`
	Message     string `json:"message"`
}
type AccountSecurityVO struct {
	Account       string `json:"account"`
	RecoveryEmail string `json:"recoveryEmail"`
}
type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
}
