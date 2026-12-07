package dto

type MeResponse struct {
	AOEmployeeID int64    `json:"ao_employee_id"`
	Login        string   `json:"login"`
	FullName     string   `json:"full_name"`
	Email        string   `json:"email"`
	AORole       string   `json:"ao_role"`
	Roles        []string `json:"roles"`
	IsAdmin      bool     `json:"is_admin"`
	MentorID     *uint    `json:"mentor_id,omitempty"`
	EmployeeID   *uint    `json:"employee_id,omitempty"`
	OnboardingID *uint    `json:"onboarding_id,omitempty"`
}
