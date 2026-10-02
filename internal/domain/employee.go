package domain

import (
	"time"
)

type Employee struct {
	ID          uint       `gorm:"column:id;primaryKey" json:"id"`
	ExternalID  string     `gorm:"column:external_id" json:"external_id"`
	FullName    string     `gorm:"column:full_name" json:"full_name"`
	YearOfBirth int        `gorm:"column:year_of_birth" json:"year_of_birth"`
	Email       string     `gorm:"column:email" json:"email"`
	Phone       string     `gorm:"column:phone" json:"phone"`
	MentorID    *uint      `gorm:"column:mentor_id" json:"mentor_id,omitempty"`
	Mentor      *Mentor    `gorm:"foreignKey:MentorID" json:"mentor,omitempty"`
	IsActive    bool       `gorm:"column:is_active" json:"is_active"`
	DeletedAt   *time.Time `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
}
