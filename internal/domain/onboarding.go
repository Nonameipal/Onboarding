package domain

import (
	"time"
)

type Onboarding struct {
	ID               uint       `gorm:"column:id;primaryKey" json:"id"`
	EmployeeID       uint       `gorm:"column:employee_id" json:"employee_id"`
	Employee         *Employee  `gorm:"foreignKey:EmployeeID" json:"employee,omitempty"`
	MentorID         *uint      `gorm:"column:mentor_id" json:"mentor_id,omitempty"`
	Mentor           *Mentor    `gorm:"foreignKey:MentorID" json:"mentor,omitempty"`
	StartedAt        time.Time  `gorm:"column:started_at" json:"started_at"`
	Status           string     `gorm:"column:status" json:"status"`
	PlannedEndDate   *time.Time `gorm:"column:planned_end_date" json:"planned_end_date,omitempty"`
	ActualEndDate    *time.Time `gorm:"column:actual_end_date" json:"actual_end_date,omitempty"`
	ExtendedDeadline *time.Time `gorm:"column:extended_deadline" json:"extended_deadline,omitempty"`
	FinalTestPassed  bool       `gorm:"column:final_test_passed" json:"final_test_passed"`
	FinalTestDate    *time.Time `gorm:"column:final_test_date" json:"final_test_date,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at" json:"updated_at"`
	DeletedAt        *time.Time `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
}

func (Onboarding) TableName() string {
	return "onboardings"
}
