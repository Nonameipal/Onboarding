package domain

import (
	"time"
)

type WelcomeContent struct {
	ID         uint       `gorm:"column:id;primaryKey" json:"id"`
	Topic      string     `gorm:"column:topic" json:"topic"`
	Content    string     `gorm:"column:content" json:"content"`
	FileName   string     `gorm:"column:file_name" json:"file_name"`
	StoreName  string     `gorm:"column:store_name" json:"store_name"`
	FileFormat string     `gorm:"column:file_format" json:"file_format"`
	FilePath   string     `gorm:"column:file_path" json:"file_path"`
	CreatedAt  time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt  *time.Time `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
}
