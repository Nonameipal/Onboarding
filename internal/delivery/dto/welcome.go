package dto

import "time"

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

type UpdateWelcomeContentRequest struct {
	Topic      string `json:"topic"`
	Content    string `json:"content"`
	FileName   string `json:"file_name"`
	FileFormat string `json:"file_format"`
	FilePath   string `json:"file_path"`
}

type WelcomeContentResponse struct {
	ID         uint   `json:"id"`
	Topic      string `json:"topic"`
	Content    string `json:"content"`
	FileName   string `json:"file_name"`
	FileFormat string `json:"file_format"`
	FilePath   string `json:"file_path"`
}

