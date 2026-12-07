package domain

import (
	"time"
)

type TrainingProgress struct {
	ID                 uint              `gorm:"column:id;primaryKey" json:"id"`
	EmployeeID         uint              `gorm:"column:employee_id;not null;uniqueIndex:idx_training_progress_employee_template" json:"employee_id"`
	Employee           *Employee         `gorm:"foreignKey:EmployeeID;constraint:OnDelete:CASCADE" json:"employee,omitempty"`
	TrainingTemplateID uint              `gorm:"column:training_template_id;not null;uniqueIndex:idx_training_progress_employee_template" json:"training_template_id"`
	TrainingTemplate   *TrainingTemplate `gorm:"foreignKey:TrainingTemplateID;constraint:OnDelete:CASCADE" json:"training_template,omitempty"`
	CompletedStatus    string            `gorm:"column:completed_status;type:varchar(100);not null" json:"completed_status"`
	CompletionDate     *time.Time        `gorm:"column:completion_date" json:"completion_date,omitempty"`
	StartedAt          *time.Time        `gorm:"column:started_at" json:"started_at,omitempty"`
	Score              *int              `gorm:"column:score" json:"score,omitempty"`
}
