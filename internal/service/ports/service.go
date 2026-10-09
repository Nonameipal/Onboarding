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

	GetWelcomeSection(ctx context.Context, onboardingID uint) (*dto.WelcomeSectionResponse, error)
	ToggleWelcomeProgress(ctx context.Context, onboardingID uint, welcomeContentID uint) (*dto.ToggleWelcomeResponse, error)
	CreateWelcomeContent(ctx context.Context, req dto.CreateWelcomeContentRequest) (*dto.WelcomeProgressResponse, error)

	GetTrainingSection(ctx context.Context, onboardingID uint) (*dto.TrainingSectionResponse, error)
	ToggleTrainingProgress(ctx context.Context, onboardingID uint, trainingTemplateID uint) (*dto.ToggleTrainingResponse, error)
	AddTrainingMaterial(ctx context.Context, onboardingID uint, req dto.CreateTrainingMaterialRequest) (*dto.TrainingProgressResponse, error)

	SeedInitialData(ctx context.Context) error
}
