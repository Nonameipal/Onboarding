package dto

import "time"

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

type UpdateTrainingMaterialRequest struct {
	MaterialName string `json:"material_name"`
	Description  string `json:"description"`
	FileName     string `json:"file_name"`
	FileFormat   string `json:"file_format"`
	FilePath     string `json:"file_path"`
	IsRequired   bool   `json:"is_required"`
}

type TrainingTemplateResponse struct {
	ID           uint   `json:"id"`
	MaterialName string `json:"material_name"`
	Description  string `json:"description"`
	FileName     string `json:"file_name"`
	FileFormat   string `json:"file_format"`
	FilePath     string `json:"file_path"`
	IsRequired   bool   `json:"is_required"`
	OrderNumber  int    `json:"order_number"`
}
