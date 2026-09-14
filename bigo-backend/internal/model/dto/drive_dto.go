package dto

type LearningDriveFileVO struct {
	ID           int64  `json:"id"`
	OriginalName string `json:"originalName"`
	ContentType  string `json:"contentType"`
	SizeBytes    int64  `json:"sizeBytes"`
	CreatedAt    string `json:"createdAt"`
}

type LearningDriveVO struct {
	Files        []LearningDriveFileVO `json:"files"`
	UsedBytes    int64                 `json:"usedBytes"`
	QuotaBytes   int64                 `json:"quotaBytes"`
	MaxFileBytes int64                 `json:"maxFileBytes"`
	Unlimited    bool                  `json:"unlimited"`
}
