package domain

import (
	"time"
)

type WelcomeProgress struct {
	ID               uint            `gorm:"column:id;primaryKey" json:"id"`
	EmployeeID       uint            `gorm:"column:employee_id;not null;uniqueIndex:idx_welcome_progress_employee_content" json:"employee_id"`
	Employee         *Employee       `gorm:"foreignKey:EmployeeID;constraint:OnDelete:CASCADE" json:"employee,omitempty"`
	WelcomeContentID uint            `gorm:"column:welcome_content_id;not null;uniqueIndex:idx_welcome_progress_employee_content" json:"welcome_content_id"`
	WelcomeContent   *WelcomeContent `gorm:"foreignKey:WelcomeContentID;constraint:OnDelete:CASCADE" json:"welcome_content,omitempty"`
	CompletedStatus  string          `gorm:"column:completed_status;type:varchar(100);not null" json:"completed_status"`
	CompletionDate   *time.Time      `gorm:"column:completion_date" json:"completion_date,omitempty"`
}
