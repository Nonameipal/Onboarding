package dto

type CreateMentorRequest struct {
	AOEmployeeID int64 `json:"ao_employee_id" binding:"required,gt=0"`
}

type UpdateMentorRequest struct {
	FullName *string `json:"full_name,omitempty"`
	Email    *string `json:"email,omitempty"`
	Phone    *string `json:"phone,omitempty"`
}

type MentorResponse struct {
	ID           uint   `json:"id"`
	AOEmployeeID int64  `json:"ao_employee_id"`
	Login        string `json:"login"`
	FullName     string `json:"full_name"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
}

type MentorItemResponse = MentorResponse
