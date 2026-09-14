package dto

type SaveDriveSettingRequest struct {
	MaxFileSizeMB int64 `json:"maxFileSizeMb" binding:"required"`
	UserQuotaMB   int64 `json:"userQuotaMb" binding:"required"`
}

type DriveSettingVO struct {
	MaxFileSizeMB int64  `json:"maxFileSizeMb"`
	UserQuotaMB   int64  `json:"userQuotaMb"`
	Source        string `json:"source"`
}
