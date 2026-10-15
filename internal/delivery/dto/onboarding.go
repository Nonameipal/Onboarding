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
	WelcomePercent   int       `json:"welcome_percent"`
	TrainingPercent  int       `json:"training_percent"`
	OverallProgress  int       `json:"overall_progress"`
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

type WelcomeProgressResponse struct {
	ID               uint       `json:"id"`
	WelcomeContentID uint       `json:"welcome_content_id"`
	Topic            string     `json:"topic,omitempty"`
	Content          string     `json:"content,omitempty"`
	FileName         string     `json:"file_name,omitempty"`
	FileFormat       string     `json:"file_format,omitempty"`
	FilePath         string     `json:"file_path,omitempty"`
	CompletedStatus  string     `json:"completed_status"`
	CompletionDate   *time.Time `json:"completion_date,omitempty"`
}

type TrainingProgressResponse struct {
	ID                 uint       `json:"id"`
	TrainingTemplateID uint       `json:"training_template_id"`
	MaterialName       string     `json:"material_name,omitempty"`
	Description        string     `json:"description,omitempty"`
	FileName           string     `json:"file_name,omitempty"`
	FileFormat         string     `json:"file_format,omitempty"`
	FilePath           string     `json:"file_path,omitempty"`
	IsRequired         bool       `json:"is_required"`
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

type WelcomeSectionResponse struct {
	OnboardingID   uint                      `json:"onboarding_id"`
	EmployeeID     uint                      `json:"employee_id"`
	TotalTopics    int                       `json:"total_topics"`
	CompletedCount int                       `json:"completed_count"`
	Percent        int                       `json:"percent"`
	Topics         []WelcomeProgressResponse `json:"topics"`
}

type ToggleWelcomeResponse struct {
	WelcomeContentID uint       `json:"welcome_content_id"`
	CompletedStatus  string     `json:"completed_status"`
	CompletionDate   *time.Time `json:"completion_date,omitempty"`
	TotalTopics      int        `json:"total_topics"`
	CompletedCount   int        `json:"completed_count"`
	Percent          int        `json:"percent"`
	OverallProgress  int        `json:"overall_progress"`
}

type CreateWelcomeContentRequest struct {
	Topic      string `json:"topic" binding:"required"`
	Content    string `json:"content"`
	FileName   string `json:"file_name"`
	FileFormat string `json:"file_format"`
	FilePath   string `json:"file_path"`
}

type TrainingSectionResponse struct {
	OnboardingID   uint                       `json:"onboarding_id"`
	EmployeeID     uint                       `json:"employee_id"`
	TotalMaterials int                        `json:"total_materials"`
	CompletedCount int                        `json:"completed_count"`
	Percent        int                        `json:"percent"`
	Materials      []TrainingProgressResponse `json:"materials"`
}

type CreateTrainingMaterialRequest struct {
	MaterialName string `json:"material_name" binding:"required"`
	Description  string `json:"description"`
	FileName     string `json:"file_name"`
	FileFormat   string `json:"file_format"` // "link", "video", "document", "other"
	FilePath     string `json:"file_path"`   // URL or path
	IsRequired   bool   `json:"is_required"`
}

type ToggleTrainingResponse struct {
	TrainingTemplateID uint       `json:"training_template_id"`
	CompletedStatus    string     `json:"completed_status"`
	CompletionDate     *time.Time `json:"completion_date,omitempty"`
	TotalMaterials     int        `json:"total_materials"`
	CompletedCount     int        `json:"completed_count"`
	Percent            int        `json:"percent"`
	OverallProgress    int        `json:"overall_progress"`
}
