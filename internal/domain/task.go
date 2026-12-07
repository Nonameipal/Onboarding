package domain

import "time"

type Task struct {
	ID             uint        `gorm:"column:id;primaryKey" json:"id"`
	OnboardingID   uint        `gorm:"column:onboarding_id;not null;index" json:"onboarding_id"`
	Onboarding     *Onboarding `gorm:"foreignKey:OnboardingID;constraint:OnDelete:CASCADE" json:"onboarding,omitempty"`
	Title          string      `gorm:"column:title;type:varchar(500);not null" json:"title"`
	Description    string      `gorm:"column:description;type:text;not null;default:''" json:"description"`
	Deadline       *time.Time  `gorm:"column:deadline" json:"deadline,omitempty"`
	CuratorID      *uint       `gorm:"column:curator_id;index" json:"curator_id,omitempty"`
	Curator        *Mentor     `gorm:"foreignKey:CuratorID;constraint:OnDelete:SET NULL" json:"curator,omitempty"`
	Status         string      `gorm:"column:status;type:varchar(255);not null;default:''" json:"status"`
	CreationDate   *time.Time  `gorm:"column:creation_date" json:"creation_date,omitempty"`
	CompletionDate *time.Time  `gorm:"column:completion_date" json:"completion_date,omitempty"`
	DeletedAt      *time.Time  `gorm:"column:deleted_at;index" json:"deleted_at"`
}
