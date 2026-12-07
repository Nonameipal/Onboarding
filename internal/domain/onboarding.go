package domain

import (
	"time"
)

type Onboarding struct {
	ID               uint       `gorm:"column:id;primaryKey" json:"id"`
	EmployeeID       uint       `gorm:"column:employee_id;not null;index" json:"employee_id"`
	Employee         *Employee  `gorm:"foreignKey:EmployeeID;constraint:OnDelete:CASCADE" json:"employee,omitempty"`
	MentorID         *uint      `gorm:"column:mentor_id;index" json:"mentor_id,omitempty"`
	Mentor           *Mentor    `gorm:"foreignKey:MentorID;constraint:OnDelete:SET NULL" json:"mentor,omitempty"`
	StartedAt        time.Time  `gorm:"column:started_at;not null" json:"started_at"`
	Status           string     `gorm:"column:status;type:varchar(255);not null;index" json:"status"`
	PlannedEndDate   *time.Time `gorm:"column:planned_end_date" json:"planned_end_date,omitempty"`
	ActualEndDate    *time.Time `gorm:"column:actual_end_date" json:"actual_end_date,omitempty"`
	ExtendedDeadline *time.Time `gorm:"column:extended_deadline" json:"extended_deadline,omitempty"`
	FinalTestPassed  bool       `gorm:"column:final_test_passed;not null;default:false" json:"final_test_passed"`
	FinalTestDate    *time.Time `gorm:"column:final_test_date" json:"final_test_date,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at;not null;default:now()" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at;not null;default:now()" json:"updated_at"`
	DeletedAt        *time.Time `gorm:"column:deleted_at;index" json:"deleted_at,omitempty"`
}

func (Onboarding) TableName() string {
	return "onboardings"
}
