package ports

import (
	"context"

	"Onboarding/internal/delivery/dto"
)

type OnboardingService interface {
	GetMentors(ctx context.Context) ([]dto.MentorItemResponse, error)
	CreateEmployee(ctx context.Context, req dto.CreateEmployeeRequest) (*dto.EmployeeResponse, error)
	StartOnboarding(ctx context.Context, req dto.StartOnboardingRequest) (*dto.OnboardingResponse, error)
	GetOnboardingCards(ctx context.Context) ([]dto.OnboardingCardResponse, error)
	GetOnboardingDetails(ctx context.Context, id uint) (*dto.OnboardingDetailsResponse, error)

	CreateTask(ctx context.Context, onboardingID uint, req dto.CreateTaskRequest) (*dto.TaskResponse, error)
	UpdateTask(ctx context.Context, taskID uint, req dto.UpdateTaskRequest) (*dto.TaskResponse, error)
	DeleteTask(ctx context.Context, taskID uint) error
	GetTasks(ctx context.Context, onboardingID uint) ([]dto.TaskResponse, error)
	GetTaskProgress(ctx context.Context, onboardingID uint) (*dto.TaskProgressResponse, error)

	CreateManagerAssessment(ctx context.Context, onboardingID uint, req dto.CreateManagerAssessmentRequest) (*dto.ManagerAssessmentResponse, error)
	GetManagerAssessment(ctx context.Context, onboardingID uint) (*dto.ManagerAssessmentResponse, error)
}
