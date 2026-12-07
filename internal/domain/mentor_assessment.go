package domain

import (
	"time"
)

type MentorAssessment struct {
	ID             uint        `gorm:"column:id;primaryKey" json:"id"`
	OnboardingID   uint        `gorm:"column:onboarding_id;not null;index" json:"onboarding_id"`
	Onboarding     *Onboarding `gorm:"foreignKey:OnboardingID;constraint:OnDelete:CASCADE" json:"onboarding,omitempty"`
	MentorID       uint        `gorm:"column:mentor_id;not null;index" json:"mentor_id"`
	Mentor         *Mentor     `gorm:"foreignKey:MentorID;constraint:OnDelete:RESTRICT" json:"mentor,omitempty"`
	Comment        string      `gorm:"column:comment;type:text;not null;default:''" json:"comment"`
	Decision       string      `gorm:"column:decision;type:varchar(255);not null" json:"decision"`
	NewDate        *time.Time  `gorm:"column:new_date" json:"new_date,omitempty"`
	AssessmentDate *time.Time  `gorm:"column:assessment_date" json:"assessment_date,omitempty"`
	DeletedAt      *time.Time  `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}
