package model

import (
	"time"

	"gorm.io/gorm"
)

// BaseEntity 对应原项目中的 BaseEntity.java
// 我们使用 GORM 的约定，或自定义结构体
type BaseEntity struct {
	CreatedAt time.Time      `gorm:"column:created_at;not null;<-:create" json:"createdAt"`
	UpdatedAt time.Time      `gorm:"column:updated_at;not null" json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"` // 使用 GORM 的软删除特性，替代原先的 deleted 字段
}

// BeforeCreate GORM 钩子：对应 @PrePersist
func (base *BaseEntity) BeforeCreate(tx *gorm.DB) (err error) {
	now := time.Now()
	base.CreatedAt = now
	base.UpdatedAt = now
	return
}

// BeforeUpdate GORM 钩子：对应 @PreUpdate
func (base *BaseEntity) BeforeUpdate(tx *gorm.DB) (err error) {
	base.UpdatedAt = time.Now()
	return
}
