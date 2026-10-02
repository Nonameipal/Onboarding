package domain

import (
	"time"
)

type WelcomeProgress struct {
	ID               uint            `gorm:"column:id;primaryKey" json:"id"`
	EmployeeID       uint            `gorm:"column:employee_id" json:"employee_id"`
	Employee         *Employee       `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	WelcomeContentID uint            `gorm:"column:welcome_content_id" json:"welcome_content_id"`
	WelcomeContent   *WelcomeContent `gorm:"foreignKey:WelcomeContentID" json:"welcome_content,omitempty"`
	CompletedStatus  string          `gorm:"column:completed_status" json:"completed_status"`
	CompletionDate   *time.Time      `gorm:"column:completion_date" json:"completion_date,omitempty"`
}
