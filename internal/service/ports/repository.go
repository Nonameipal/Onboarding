package ports

import (
	"context"

	"Onboarding/internal/domain"
)

// EmployeeDirectory — справочник сотрудников ActiveOne.
type EmployeeDirectory interface {
	GetEmployee(ctx context.Context, id int64) (*domain.DirectoryEmployee, error)
	Search(ctx context.Context, query string, limit int) ([]domain.DirectoryEmployee, error)
	AddRole(ctx context.Context, aoEmployeeID int64, role string) error
	RemoveRole(ctx context.Context, aoEmployeeID int64, role string) error
}


type MentorRepository interface {
	List(ctx context.Context, status string) ([]domain.Mentor, error)
	GetByID(ctx context.Context, id uint) (*domain.Mentor, error)
	GetByAOEmployeeID(ctx context.Context, aoEmployeeID int64) (*domain.Mentor, error)
	Create(ctx context.Context, mentor *domain.Mentor) error
	Update(ctx context.Context, mentor *domain.Mentor) error
	Delete(ctx context.Context, id uint) error
	Restore(ctx context.Context, id uint) error
}

type EmployeeRepository interface {
	Create(ctx context.Context, employee *domain.Employee) error
	GetByID(ctx context.Context, id uint) (*domain.Employee, error)
	GetByAOEmployeeID(ctx context.Context, aoEmployeeID int64) (*domain.Employee, error)
	List(ctx context.Context, status string) ([]domain.Employee, error)
	Update(ctx context.Context, employee *domain.Employee) error
	Delete(ctx context.Context, id uint) error
	Restore(ctx context.Context, id uint) error
	HasActiveByMentorID(ctx context.Context, mentorID uint) (bool, error)
}

type OnboardingRepository interface {
	Create(ctx context.Context, onboarding *domain.Onboarding) error
	GetByID(ctx context.Context, id uint) (*domain.Onboarding, error)
	GetByEmployeeID(ctx context.Context, employeeID uint) (*domain.Onboarding, error)
	ListCards(ctx context.Context, status string, mentorID *uint, search string) ([]domain.Onboarding, error)
	GetDetails(ctx context.Context, id uint) (*domain.Onboarding, []domain.Task, []domain.WelcomeProgress, []domain.TrainingProgress, []domain.MentorAssessment, error)
	Update(ctx context.Context, onboarding *domain.Onboarding) error
	Delete(ctx context.Context, id uint) error

	EnsureWelcomeProgress(ctx context.Context, employeeID uint) ([]domain.WelcomeProgress, error)
	ToggleWelcomeProgress(ctx context.Context, employeeID uint, welcomeContentID uint) (*domain.WelcomeProgress, error)
	CreateWelcomeContent(ctx context.Context, content *domain.WelcomeContent) error
	GetWelcomeContentByID(ctx context.Context, id uint) (*domain.WelcomeContent, error)
	UpdateWelcomeContent(ctx context.Context, content *domain.WelcomeContent) error
	DeleteWelcomeContent(ctx context.Context, id uint) error
	ListWelcomeContents(ctx context.Context) ([]domain.WelcomeContent, error)

	EnsureTrainingProgress(ctx context.Context, employeeID uint) ([]domain.TrainingProgress, error)
	ToggleTrainingProgress(ctx context.Context, employeeID uint, trainingTemplateID uint) (*domain.TrainingProgress, error)
	CreateTrainingTemplate(ctx context.Context, template *domain.TrainingTemplate) error
	GetTrainingTemplateByID(ctx context.Context, id uint) (*domain.TrainingTemplate, error)
	UpdateTrainingTemplate(ctx context.Context, template *domain.TrainingTemplate) error
	DeleteTrainingTemplate(ctx context.Context, id uint) error
	ListTrainingTemplates(ctx context.Context) ([]domain.TrainingTemplate, error)

	GetFinalTestQuestions(ctx context.Context) ([]domain.Question, error)
	CreateQuestion(ctx context.Context, question *domain.Question) error
	UpdateQuestion(ctx context.Context, question *domain.Question) error
	DeleteQuestion(ctx context.Context, id uint) error
}

type TaskRepository interface {
	Create(ctx context.Context, task *domain.Task) error
	GetByID(ctx context.Context, id uint) (*domain.Task, error)
	Update(ctx context.Context, task *domain.Task) error
	Delete(ctx context.Context, id uint) error
	ListByOnboardingID(ctx context.Context, onboardingID uint) ([]domain.Task, error)
	CountByOnboardingID(ctx context.Context, onboardingID uint) (total int64, completed int64, err error)
}

type MentorAssessmentRepository interface {
	Create(ctx context.Context, assessment *domain.MentorAssessment) error
	GetLatestByOnboardingID(ctx context.Context, onboardingID uint) (*domain.MentorAssessment, error)
}

// FileStorage — хранилище файлов материалов.
type FileStorage interface {
	Check(file domain.UploadFile) (string, error)
	Save(ctx context.Context, file domain.UploadFile) (*domain.StoredFile, error)
}
