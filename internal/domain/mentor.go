package domain

import (
	"time"
)

// Mentor — наставник. Это сотрудник из ActiveOne (AOEmployeeID), ФИО и контакты
// сохраняются копией на момент назначения.
type Mentor struct {
	ID           uint       `gorm:"column:id;primaryKey" json:"id"`
	AOEmployeeID int64      `gorm:"column:ao_employee_id;not null;uniqueIndex" json:"ao_employee_id"`
	Login        string     `gorm:"column:login;type:varchar(255);not null;default:''" json:"login"`
	FullName     string     `gorm:"column:full_name;type:varchar(255);not null" json:"full_name"`
	Email        string     `gorm:"column:email;type:varchar(255);not null;default:''" json:"email"`
	Phone        string     `gorm:"column:phone;type:varchar(64);not null;default:''" json:"phone"`
	CreatedAt    time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	DeletedAt    *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}
