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
}
