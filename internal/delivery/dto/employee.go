package dto

type CreateEmployeeRequest struct {
	FullName    string `json:"full_name" binding:"required"`
	YearOfBirth int    `json:"year_of_birth" binding:"required,gt=1900"`
	Phone       string `json:"phone" binding:"required"`
	MentorID    uint   `json:"mentor_id" binding:"required,gt=0"`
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
	FullName       string `json:"full_name"`
	YearOfBirth    int    `json:"year_of_birth"`
	Phone          string `json:"phone"`
	MentorID       *uint  `json:"mentor_id,omitempty"`
	MentorFullName string `json:"mentor_full_name,omitempty"`
	IsActive       bool   `json:"is_active"`
}
