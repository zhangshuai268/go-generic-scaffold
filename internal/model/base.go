package model

import "time"

type BaseModel struct {
	ID        int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}

type SoftDeleteModel struct {
	BaseModel
	DeletedAt *time.Time `gorm:"index" json:"deletedAt,omitempty"`
}
