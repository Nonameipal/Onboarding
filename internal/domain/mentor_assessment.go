package domain

import (
	"time"
)

type MentorAssessment struct {
	ID             uint        `gorm:"column:id;primaryKey" json:"id"`
	OnboardingID   uint        `gorm:"column:onboarding_id" json:"onboarding_id"`
	Onboarding     *Onboarding `gorm:"foreignKey:OnboardingID" json:"onboarding,omitempty"`
	MentorID       uint        `gorm:"column:mentor_id" json:"mentor_id"`
	Mentor         *Mentor     `gorm:"foreignKey:MentorID" json:"mentor,omitempty"`
	Comment        string      `gorm:"column:comment" json:"comment"`
	Decision       string      `gorm:"column:decision" json:"decision"`
	NewDate        *time.Time  `gorm:"column:new_date" json:"new_date,omitempty"`
	AssessmentDate *time.Time  `gorm:"column:assessment_date" json:"assessment_date,omitempty"`
	DeletedAt      *time.Time  `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
}
