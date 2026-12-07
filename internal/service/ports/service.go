package ports

import (
	"context"

	auth "github.com/Nonameipal/AO"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
)

// AccessService — кто пользователь в Онбординге и к чему у него есть доступ.
type AccessService interface {
	ResolveActor(ctx context.Context, claims *auth.Claims) (*domain.Actor, error)
	GetOnboarding(ctx context.Context, id uint) (*domain.Onboarding, error)
	GetTask(ctx context.Context, id uint) (*domain.Task, error)
	Me(ctx context.Context, actor *domain.Actor) (*dto.MeResponse, error)
}

type OnboardingService interface {
	SearchUsers(ctx context.Context, query string) ([]dto.UserResponse, error)

	GetEmployees(ctx context.Context, status string) ([]dto.EmployeeResponse, error)
	GetEmployeeByID(ctx context.Context, id uint) (*dto.EmployeeResponse, error)
	CreateEmployee(ctx context.Context, req dto.CreateEmployeeRequest) (*dto.EmployeeResponse, error)
	UpdateEmployee(ctx context.Context, id uint, req dto.UpdateEmployeeRequest) (*dto.EmployeeResponse, error)
	DeleteEmployee(ctx context.Context, id uint) error
	RestoreEmployee(ctx context.Context, id uint) error

	GetMentors(ctx context.Context, status string) ([]dto.MentorResponse, error)
	GetMentorByID(ctx context.Context, id uint) (*dto.MentorResponse, error)
	CreateMentor(ctx context.Context, req dto.CreateMentorRequest) (*dto.MentorResponse, error)
	UpdateMentor(ctx context.Context, id uint, req dto.UpdateMentorRequest) (*dto.MentorResponse, error)
	DeleteMentor(ctx context.Context, id uint) error
	RestoreMentor(ctx context.Context, id uint) error

	StartOnboarding(ctx context.Context, req dto.StartOnboardingRequest) (*dto.OnboardingResponse, error)
	GetOnboardingCards(ctx context.Context, status string, mentorID *uint, search string) ([]dto.OnboardingCardResponse, error)
	GetOnboardingDetails(ctx context.Context, id uint) (*dto.OnboardingDetailsResponse, error)
	UpdateOnboarding(ctx context.Context, id uint, req dto.UpdateOnboardingRequest) (*dto.OnboardingDetailsResponse, error)
	DeleteOnboarding(ctx context.Context, id uint) error

	GetWelcomeSection(ctx context.Context, onboardingID uint) (*dto.WelcomeSectionResponse, error)
	ToggleWelcomeProgress(ctx context.Context, onboardingID uint, welcomeContentID uint) (*dto.ToggleWelcomeResponse, error)
	CreateWelcomeContent(ctx context.Context, input domain.WelcomeContentInput) (*dto.WelcomeContentResponse, error)
	UpdateWelcomeContent(ctx context.Context, id uint, input domain.WelcomeContentInput) (*dto.WelcomeContentResponse, error)
	DeleteWelcomeContent(ctx context.Context, id uint) error
	ListWelcomeContents(ctx context.Context) ([]dto.WelcomeContentResponse, error)

	GetTrainingSection(ctx context.Context, onboardingID uint) (*dto.TrainingSectionResponse, error)
	ToggleTrainingProgress(ctx context.Context, onboardingID uint, trainingTemplateID uint) (*dto.ToggleTrainingResponse, error)
	CreateTrainingTemplate(ctx context.Context, input domain.TrainingTemplateInput) (*dto.TrainingTemplateResponse, error)
	UpdateTrainingTemplate(ctx context.Context, id uint, input domain.TrainingTemplateInput) (*dto.TrainingTemplateResponse, error)
	DeleteTrainingTemplate(ctx context.Context, id uint) error
	ListTrainingTemplates(ctx context.Context) ([]dto.TrainingTemplateResponse, error)

	CreateTask(ctx context.Context, onboardingID uint, req dto.CreateTaskRequest) (*dto.TaskResponse, error)
	UpdateTask(ctx context.Context, taskID uint, req dto.UpdateTaskRequest) (*dto.TaskResponse, error)
	DeleteTask(ctx context.Context, taskID uint) error
	GetTaskByID(ctx context.Context, taskID uint) (*dto.TaskResponse, error)
	GetTasks(ctx context.Context, onboardingID uint) ([]dto.TaskResponse, error)
	GetTaskProgress(ctx context.Context, onboardingID uint) (*dto.TaskProgressResponse, error)

	CreateManagerAssessment(ctx context.Context, onboardingID uint, req dto.CreateManagerAssessmentRequest) (*dto.ManagerAssessmentResponse, error)
	GetManagerAssessment(ctx context.Context, onboardingID uint) (*dto.ManagerAssessmentResponse, error)
	GetFinalTest(ctx context.Context, onboardingID uint) ([]dto.FinalTestQuestion, error)
	SubmitFinalTest(ctx context.Context, onboardingID uint, req dto.SubmitTestRequest) (*dto.TestResultResponse, error)
	ResetFinalTest(ctx context.Context, onboardingID uint) (*dto.ResetTestResponse, error)

	ListQuestions(ctx context.Context) ([]dto.QuestionResponse, error)
	CreateQuestion(ctx context.Context, req dto.CreateQuestionRequest) (*dto.QuestionResponse, error)
	UpdateQuestion(ctx context.Context, id uint, req dto.UpdateQuestionRequest) (*dto.QuestionResponse, error)
	DeleteQuestion(ctx context.Context, id uint) error
}
