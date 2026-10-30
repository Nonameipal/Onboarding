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
	ID               uint       `json:"id"`
	EmployeeID       uint       `json:"employee_id"`
	EmployeeFullName string     `json:"employee_full_name"`
	YearOfBirth      int        `json:"year_of_birth"`
	Phone            string     `json:"phone"`
	MentorID         *uint      `json:"mentor_id,omitempty"`
	MentorFullName   string     `json:"mentor_full_name,omitempty"`
	Status           string     `json:"status"`
	StartedAt        time.Time  `json:"started_at"`
	WelcomePercent   int        `json:"welcome_percent"`
	TrainingPercent  int        `json:"training_percent"`
	OverallProgress  int        `json:"overall_progress"`
	FinalTestPassed  bool       `json:"final_test_passed"`
	FinalTestDate    *time.Time `json:"final_test_date,omitempty"`
}

type OnboardingDetailsResponse struct {
	OnboardingCardResponse
	WelcomePercent    int                            `json:"welcome_percent"`
	WelcomeCompleted  int                            `json:"welcome_completed"`
	WelcomeTotal      int                            `json:"welcome_total"`
	TrainingPercent   int                            `json:"training_percent"`
	TrainingCompleted int                            `json:"training_completed"`
	TrainingTotal     int                            `json:"training_total"`
	OverallProgress   int                            `json:"overall_progress"`
	Tasks             []TaskItemResponse             `json:"tasks"`
	WelcomeProgress   []WelcomeProgressResponse      `json:"welcome_progress"`
	TrainingProgress  []TrainingProgressResponse     `json:"training_progress"`
	Assessments       []MentorAssessmentItemResponse `json:"mentor_assessments"`
}

type TaskItemResponse struct {
	ID              uint       `json:"id"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Status          string     `json:"status"`
	Deadline        *time.Time `json:"deadline,omitempty"`
	CuratorID       *uint      `json:"curator_id,omitempty"`
	CuratorFullName string     `json:"curator_full_name,omitempty"`
	CompletionDate  *time.Time `json:"completion_date,omitempty"`
}

type MentorAssessmentItemResponse struct {
	ID             uint       `json:"id"`
	Comment        string     `json:"comment"`
	Decision       string     `json:"decision"`
	AssessmentDate *time.Time `json:"assessment_date,omitempty"`
} 

type UpdateOnboardingRequest struct { 
	MentorID   *uint  `json:"mentor_id, omitempty"`
	PlannedEndDate  *time.Time  `json:"planned_end_date, omitempty"`
}
