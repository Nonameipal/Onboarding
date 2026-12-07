package domain

import (
	"time"
)

// Employee — новичок, проходящий онбординг. Это сотрудник из ActiveOne (AOEmployeeID):
// по нему новичок узнаётся при входе.
type Employee struct {
	ID           uint       `gorm:"column:id;primaryKey" json:"id"`
	AOEmployeeID int64      `gorm:"column:ao_employee_id;not null;uniqueIndex" json:"ao_employee_id"`
	Login        string     `gorm:"column:login;type:varchar(255);not null;default:''" json:"login"`
	FullName     string     `gorm:"column:full_name;type:varchar(255);not null" json:"full_name"`
	YearOfBirth  int        `gorm:"column:year_of_birth;not null;default:0" json:"year_of_birth"`
	Email        string     `gorm:"column:email;type:varchar(255);not null;default:''" json:"email"`
	Phone        string     `gorm:"column:phone;type:varchar(64);not null;default:''" json:"phone"`
	MentorID     *uint      `gorm:"column:mentor_id;index" json:"mentor_id,omitempty"`
	Mentor       *Mentor    `gorm:"foreignKey:MentorID;constraint:OnDelete:SET NULL" json:"mentor,omitempty"`
	IsActive     bool       `gorm:"column:is_active;not null;default:true" json:"is_active"`
	CreatedAt    time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	DeletedAt    *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}
