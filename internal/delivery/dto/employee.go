package dto

// CreateEmployeeRequest — новичок выбирается из сотрудников ActiveOne.
// ФИО, email и телефон берутся из ActiveOne; phone можно переопределить.
type CreateEmployeeRequest struct {
	AOEmployeeID int64  `json:"ao_employee_id" binding:"required,gt=0"`
	MentorID     uint   `json:"mentor_id" binding:"required,gt=0"`
	YearOfBirth  int    `json:"year_of_birth,omitempty"`
	Phone        string `json:"phone,omitempty"`
}

type UpdateEmployeeRequest struct {
	FullName    *string `json:"full_name,omitempty"`
	YearOfBirth *int    `json:"year_of_birth,omitempty"`
	Phone       *string `json:"phone,omitempty"`
	MentorID    *uint   `json:"mentor_id,omitempty"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

type EmployeeResponse struct {
	ID             uint   `json:"id"`
	AOEmployeeID   int64  `json:"ao_employee_id"`
	Login          string `json:"login"`
	FullName       string `json:"full_name"`
	YearOfBirth    int    `json:"year_of_birth"`
	Email          string `json:"email"`
	Phone          string `json:"phone"`
	MentorID       *uint  `json:"mentor_id,omitempty"`
	MentorFullName string `json:"mentor_full_name,omitempty"`
	IsActive       bool   `json:"is_active"`
}
