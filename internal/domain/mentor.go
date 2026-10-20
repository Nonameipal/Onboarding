package domain

import (
	"time"
)

type Mentor struct {
	ID         uint       `gorm:"column:id;primaryKey" json:"id"`
	UserID     *uint      `gorm:"column:user_id" json:"user_id,omitempty"`
	ExternalID string     `gorm:"column:external_id" json:"external_id"`
	Email      string     `gorm:"column:email" json:"email"`
	FullName   string     `gorm:"column:full_name" json:"full_name"`
	Phone      string     `gorm:"column:phone" json:"phone"`
	DeletedAt  *time.Time `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
}
