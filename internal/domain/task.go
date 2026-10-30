package domain

import "time"

type Task struct {
	ID             uint        `gorm:"column:id;primaryKey" json:"id"`
	OnboardingID   uint        `gorm:"column:onboarding_id" json:"onboarding_id"`
	Onboarding     *Onboarding `gorm:"foreignKey:OnboardingID" json:"onboarding,omitempty"`
	Title          string      `gorm:"column:title" json:"title"`
	Description    string      `gorm:"column:description" json:"description"`
	Deadline       *time.Time  `gorm:"column:deadline" json:"deadline,omitempty"`
	CuratorID      *uint       `gorm:"column:curator_id" json:"curator_id,omitempty"`
	Curator        *Mentor     `gorm:"foreignKey:CuratorID" json:"curator,omitempty"` 
	Status         string      `gorm:"column:status" json:"status"`
	CreationDate   *time.Time  `gorm:"column:creation_date" json:"creation_date,omitempty"`
	CompletionDate *time.Time  `gorm:"column:completion_date" json:"completion_date,omitempty"` 
	DeletedAt      *time.Time  `gorm:"column:deleted_at" json:"deleted_at"`
}