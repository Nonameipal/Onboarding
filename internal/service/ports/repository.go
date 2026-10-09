package ports

import (
	"context"

	"Onboarding/internal/domain"
)

type MentorRepository interface {
	List(ctx context.Context) ([]domain.Mentor, error)
	GetByID(ctx context.Context, id uint) (*domain.Mentor, error)
}

type EmployeeRepository interface {
	Create(ctx context.Context, employee *domain.Employee) error
	GetByID(ctx context.Context, id uint) (*domain.Employee, error)
	List(ctx context.Context) ([]domain.Employee, error)
}

type OnboardingRepository interface {
	Create(ctx context.Context, onboarding *domain.Onboarding) error
	GetByID(ctx context.Context, id uint) (*domain.Onboarding, error)
	GetByEmployeeID(ctx context.Context, employeeID uint) (*domain.Onboarding, error)
	ListCards(ctx context.Context) ([]domain.Onboarding, error)
	GetDetails(ctx context.Context, id uint) (*domain.Onboarding, []domain.Task, []domain.WelcomeProgress, []domain.TrainingProgress, []domain.MentorAssessment, error)

	EnsureWelcomeProgress(ctx context.Context, employeeID uint) ([]domain.WelcomeProgress, error)
	ToggleWelcomeProgress(ctx context.Context, employeeID uint, welcomeContentID uint) (*domain.WelcomeProgress, error)
	CreateWelcomeContent(ctx context.Context, content *domain.WelcomeContent) error

	EnsureTrainingProgress(ctx context.Context, employeeID uint) ([]domain.TrainingProgress, error)
	ToggleTrainingProgress(ctx context.Context, employeeID uint, trainingTemplateID uint) (*domain.TrainingProgress, error)
	CreateTrainingTemplate(ctx context.Context, template *domain.TrainingTemplate) error

	SeedInitialData(ctx context.Context) error
}
