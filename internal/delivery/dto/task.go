package dto

import (
	"time"
)

type CreateTaskRequest struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	Deadline    *time.Time `json:"deadline,omitempty"`
	CuratorID   *uint      `json:"curator_id,omitempty"`
	Status      string     `json:"status"`
}

type UpdateTaskRequest struct {
	Title       *string    `json:"title,omitempty"`
	Description *string    `json:"description,omitempty"`
	Deadline    *time.Time `json:"deadline,omitempty"`
	CuratorID   *uint      `json:"curator_id,omitempty"`
	Status      *string    `json:"status,omitempty"`
}

type TaskResponse struct {
	ID              uint       `json:"id"`
	OnboardingID    uint       `json:"onboarding_id"`
	Title           string     `json:"title"`
	Description     string     `json:"description"`
	Deadline        *time.Time `json:"deadline,omitempty"`
	CuratorID       *uint      `json:"curator_id,omitempty"`
	CuratorFullName string     `json:"curator_full_name,omitempty"`
	Status          string     `json:"status"`
	CreationDate    *time.Time `json:"creation_date,omitempty"`
	CompletionDate  *time.Time `json:"completion_date,omitempty"`
}

type TaskProgressResponse struct {
	OnboardingID    uint    `json:"onboarding_id"`
	TotalTasks      int64   `json:"total_tasks"`
	CompletedTasks  int64   `json:"completed_tasks"`
	ProgressPercent float64 `json:"progress_percent"`
}
