package model

// LearningDriveFile stores metadata for a private object in the user's learning drive.
type LearningDriveFile struct {
	BaseEntity
	ID           int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       int64  `gorm:"column:user_id;not null;index" json:"userId"`
	OriginalName string `gorm:"column:original_name;type:varchar(255);not null" json:"originalName"`
	ObjectKey    string `gorm:"column:object_key;type:varchar(512);not null;uniqueIndex" json:"-"`
	ContentType  string `gorm:"column:content_type;type:varchar(128);not null" json:"contentType"`
	SizeBytes    int64  `gorm:"column:size_bytes;not null" json:"sizeBytes"`
}

func (LearningDriveFile) TableName() string {
	return "learning_drive_file"
}
