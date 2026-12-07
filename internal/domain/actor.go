package domain

// Сервис и роли в ActiveOne (POST /auth/employees/{id}/roles/onboarding).
// hr выдаёт super_admin; mentor и basic Онбординг выдаёт и снимает сам вместе со своими записями.
const (
	ServiceName       = "onboarding"
	ServiceRoleHR     = "hr"
	ServiceRoleMentor = "mentor"
	ServiceRoleBasic  = "basic"
)

// Роли внутри Онбординга. Определяются при каждом запросе по ID сотрудника из токена.
const (
	RoleAdmin    = "admin"    // onboarding: hr или super_admin ActiveOne
	RoleMentor   = "mentor"   // есть запись в mentors
	RoleNewcomer = "newcomer" // есть запись в employees
)

// Actor — текущий пользователь запроса.
type Actor struct {
	AOEmployeeID int64
	Login        string
	FullName     string
	Email        string
	AORole       string // роль в ActiveOne: super_admin / basic

	IsSuperAdmin bool
	IsHR         bool  // роль onboarding: hr в токене
	MentorID     *uint // mentors.id, если сотрудник — наставник
	EmployeeID   *uint // employees.id, если сотрудник — новичок
}

func (a *Actor) IsAdmin() bool {
	return a != nil && (a.IsSuperAdmin || a.IsHR)
}

func (a *Actor) IsMentor() bool {
	return a != nil && a.MentorID != nil
}

func (a *Actor) IsNewcomer() bool {
	return a != nil && a.EmployeeID != nil
}

// Roles — список ролей для ответа /me.
func (a *Actor) Roles() []string {
	roles := make([]string, 0, 3)
	if a.IsAdmin() {
		roles = append(roles, RoleAdmin)
	}
	if a.IsMentor() {
		roles = append(roles, RoleMentor)
	}
	if a.IsNewcomer() {
		roles = append(roles, RoleNewcomer)
	}
	return roles
}

// CanAccessOnboarding — может ли пользователь работать с онбордингом в одной из ролей.
func (a *Actor) CanAccessOnboarding(o *Onboarding, roles ...string) bool {
	if a == nil || o == nil {
		return false
	}
	for _, role := range roles {
		switch role {
		case RoleAdmin:
			if a.IsAdmin() {
				return true
			}
		case RoleMentor:
			if a.MentorID != nil && o.MentorID != nil && *a.MentorID == *o.MentorID {
				return true
			}
		case RoleNewcomer:
			if a.EmployeeID != nil && *a.EmployeeID == o.EmployeeID {
				return true
			}
		}
	}
	return false
}
