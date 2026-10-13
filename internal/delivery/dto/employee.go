package dto

type CreateEmployeeRequest struct {
	FullName    string `json:"full_name" binding:"required"`
	YearOfBirth int    `json:"year_of_birth" binding:"required,gt=1900"`
	Phone       string `json:"phone" binding:"required"`
	MentorID    uint   `json:"mentor_id" binding:"required,gt=0"`
}

type EmployeeResponse struct {
	ID          uint   `json:"id"`
	FullName    string `json:"full_name"`
	YearOfBirth int    `json:"year_of_birth"`
	Phone       string `json:"phone"`
	MentorID    *uint  `json:"mentor_id,omitempty"`
	IsActive    bool   `json:"is_active"`
}
