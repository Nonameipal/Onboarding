package dto

type CreateMentorRequest struct {
	UserID uint `json:"user_id" binding:"required"`
}

type UpdateMentorRequest struct {
	FullName *string `json:"full_name,omitempty"`
	Email    *string `json:"email,omitempty"`
	Phone    *string `json:"phone,omitempty"`
}

type MentorResponse struct {
	ID       uint   `json:"id"`
	UserID   uint   `json:"user_id,omitempty"`
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

type MentorItemResponse = MentorResponse
