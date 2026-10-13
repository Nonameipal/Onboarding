package dto

import (
	"time"
)


const (
	DecisionPassed   = "Онбординг успешно пройден"
	DecisionFailed   = "Онбординг не пройден"
	DecisionExtended = "Требуется дополнительное время для адаптации"
)


type CreateManagerAssessmentRequest struct {
	Comment  string     `json:"comment"`
	Decision string     `json:"decision" binding:"required"`
	NewDate  *time.Time `json:"new_date,omitempty"`
}


type ManagerAssessmentResponse struct {
	ID             uint       `json:"id"`
	OnboardingID   uint       `json:"onboarding_id"`
	MentorID       uint       `json:"mentor_id"`
	MentorFullName string     `json:"mentor_full_name"`
	Comment        string     `json:"comment"`
	Decision       string     `json:"decision"`
	NewDate        *time.Time `json:"new_date,omitempty"`
	AssessmentDate *time.Time `json:"assessment_date,omitempty"`
}