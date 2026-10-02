package dto

import (
	"time"
)

type StartOnboardingRequest struct {
	EmployeeID uint `json:"employee_id" binding:"required"`
}

type OnboardingResponse struct {
	ID         uint      `json:"id"`
	EmployeeID uint      `json:"employee_id"`
	MentorID   *uint     `json:"mentor_id,omitempty"`
	StartedAt  time.Time `json:"started_at"`
	Status     string    `json:"status"`
}

type OnboardingCardResponse struct {
	ID               uint      `json:"id"`
	EmployeeID       uint      `json:"employee_id"`
	EmployeeFullName string    `json:"employee_full_name"`
	YearOfBirth      int       `json:"year_of_birth"`
	Phone            string    `json:"phone"`
	MentorID         *uint     `json:"mentor_id,omitempty"`
	MentorFullName   string    `json:"mentor_full_name,omitempty"`
	Status           string    `json:"status"`
	StartedAt        time.Time `json:"started_at"`
}

type OnboardingDetailsResponse struct {
	OnboardingCardResponse
	Tasks            []TaskItemResponse             `json:"tasks"`
	WelcomeProgress  []WelcomeProgressResponse      `json:"welcome_progress"`
	TrainingProgress []TrainingProgressResponse     `json:"training_progress"`
	Assessments      []MentorAssessmentItemResponse `json:"mentor_assessments"`
}

type TaskItemResponse struct {
	ID             uint       `json:"id"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Status         string     `json:"status"`
	Deadline       *time.Time `json:"deadline,omitempty"`
	CompletionDate *time.Time `json:"completion_date,omitempty"`
}

type WelcomeProgressResponse struct {
	ID               uint       `json:"id"`
	WelcomeContentID uint       `json:"welcome_content_id"`
	Topic            string     `json:"topic,omitempty"`
	CompletedStatus  string     `json:"completed_status"`
	CompletionDate   *time.Time `json:"completion_date,omitempty"`
}

type TrainingProgressResponse struct {
	ID                 uint       `json:"id"`
	TrainingTemplateID uint       `json:"training_template_id"`
	MaterialName       string     `json:"material_name,omitempty"`
	CompletedStatus    string     `json:"completed_status"`
	Score              *int       `json:"score,omitempty"`
	CompletionDate     *time.Time `json:"completion_date,omitempty"`
}

type MentorAssessmentItemResponse struct {
	ID             uint       `json:"id"`
	Comment        string     `json:"comment"`
	Decision       string     `json:"decision"`
	AssessmentDate *time.Time `json:"assessment_date,omitempty"`
}
