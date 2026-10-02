package domain

import (
	"time"
)

type TrainingTemplate struct {
	ID           uint       `gorm:"column:id;primaryKey" json:"id"`
	MaterialName string     `gorm:"column:material_name" json:"material_name"`
	Description  string     `gorm:"column:description" json:"description"`
	FileName     string     `gorm:"column:file_name" json:"file_name"`
	StoreName    string     `gorm:"column:store_name" json:"store_name"`
	FileFormat   string     `gorm:"column:file_format" json:"file_format"`
	FilePath     string     `gorm:"column:file_path" json:"file_path"`
	IsRequired   bool       `gorm:"column:is_required" json:"is_required"`
	OrderNumber  int        `gorm:"column:order_number" json:"order_number"`
	CreatedAt    time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt    *time.Time `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
}
