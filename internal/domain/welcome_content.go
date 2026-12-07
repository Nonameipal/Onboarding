package domain

import (
	"time"
)

type WelcomeContent struct {
	ID         uint       `gorm:"column:id;primaryKey" json:"id"`
	Topic      string     `gorm:"column:topic;type:varchar(500);not null" json:"topic"`
	Content    string     `gorm:"column:content;type:text;not null;default:''" json:"content"`
	FileName   string     `gorm:"column:file_name;type:varchar(500);not null;default:''" json:"file_name"`
	StoreName  string     `gorm:"column:store_name;type:varchar(500);not null;default:''" json:"store_name"`
	FileFormat string     `gorm:"column:file_format;type:varchar(50);not null;default:''" json:"file_format"`
	FilePath   string     `gorm:"column:file_path;type:varchar(1000);not null;default:''" json:"file_path"`
	CreatedAt  time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
	DeletedAt  *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}
