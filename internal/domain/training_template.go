package domain

import (
	"time"
)

type TrainingTemplate struct {
	ID           uint       `gorm:"column:id;primaryKey" json:"id"`
	MaterialName string     `gorm:"column:material_name;type:varchar(500);not null" json:"material_name"`
	Description  string     `gorm:"column:description;type:text;not null;default:''" json:"description"`
	FileName     string     `gorm:"column:file_name;type:varchar(500);not null;default:''" json:"file_name"`
	StoreName    string     `gorm:"column:store_name;type:varchar(500);not null;default:''" json:"store_name"`
	FileFormat   string     `gorm:"column:file_format;type:varchar(50);not null;default:''" json:"file_format"`
	FilePath     string     `gorm:"column:file_path;type:varchar(1000);not null;default:''" json:"file_path"`
	IsRequired   bool       `gorm:"column:is_required;not null;default:false" json:"is_required"`
	OrderNumber  int        `gorm:"column:order_number;not null;default:0" json:"order_number"`
	CreatedAt    time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
	DeletedAt    *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}
