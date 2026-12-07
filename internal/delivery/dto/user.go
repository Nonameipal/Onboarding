package dto

// UserResponse — сотрудник из ActiveOne для выбора наставника или новичка.
// ID — это ID сотрудника в ActiveOne (ao_employee_id в остальных запросах).
type UserResponse struct {
	ID         int64  `json:"id"`
	Login      string `json:"login"`
	FullName   string `json:"full_name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Position   string `json:"position,omitempty"`
	Department string `json:"department,omitempty"`
}
