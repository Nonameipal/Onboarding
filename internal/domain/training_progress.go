package domain

import (
	"time"
)

type TrainingProgress struct {
	ID                 uint              `gorm:"column:id;primaryKey" json:"id"`
	EmployeeID         uint              `gorm:"column:employee_id" json:"employee_id"`
	Employee           *Employee         `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	TrainingTemplateID uint              `gorm:"column:training_template_id" json:"training_template_id"`
	TrainingTemplate   *TrainingTemplate `gorm:"foreignKey:TrainingTemplateID" json:"training_template,omitempty"`
	CompletedStatus    string            `gorm:"column:completed_status" json:"completed_status"`
	CompletionDate     *time.Time        `gorm:"column:completion_date" json:"completion_date,omitempty"`
	StartedAt          *time.Time        `gorm:"column:started_at" json:"started_at,omitempty"`
	Score              *int              `gorm:"column:score" json:"score,omitempty"`
}
