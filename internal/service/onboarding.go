package service

import (
	"context"
	"time"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
	"Onboarding/internal/service/ports"
)

type onboardingService struct {
	mentorRepo     ports.MentorRepository
	employeeRepo   ports.EmployeeRepository
	onboardingRepo ports.OnboardingRepository
	taskRepo       ports.TaskRepository
	assessmentRepo ports.MentorAssessmentRepository
}

func NewOnboardingService(
	mentorRepo ports.MentorRepository,
	employeeRepo ports.EmployeeRepository,
	onboardingRepo ports.OnboardingRepository,
	taskRepo ports.TaskRepository,
	assessmentRepo ports.MentorAssessmentRepository,
) ports.OnboardingService {
	return &onboardingService{
		mentorRepo:     mentorRepo,
		employeeRepo:   employeeRepo,
		onboardingRepo: onboardingRepo,
		taskRepo:       taskRepo,
		assessmentRepo: assessmentRepo,
	}
}

func (s *onboardingService) StartOnboarding(ctx context.Context, req dto.StartOnboardingRequest) (*dto.OnboardingResponse, error) {
	if req.EmployeeID == 0 {
		return nil, errs.ErrInvalidInput
	}

	emp, err := s.employeeRepo.GetByID(ctx, req.EmployeeID)
	if err != nil {
		return nil, err
	}

	if emp.MentorID == nil || *emp.MentorID == 0 {
		return nil, errs.ErrEmployeeHasNoMentor
	}

	existing, _ := s.onboardingRepo.GetByEmployeeID(ctx, req.EmployeeID)
	if existing != nil {
		return nil, errs.ErrOnboardingAlreadyStarted
	}

	now := time.Now()
	onboarding := domain.Onboarding{
		EmployeeID: emp.ID,
		MentorID:   emp.MentorID,
		StartedAt:  now,
		Status:     "Онбординг запущен",
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.onboardingRepo.Create(ctx, &onboarding); err != nil {
		return nil, err
	}

	return &dto.OnboardingResponse{
		ID:         onboarding.ID,
		EmployeeID: onboarding.EmployeeID,
		MentorID:   onboarding.MentorID,
		StartedAt:  onboarding.StartedAt,
		Status:     onboarding.Status,
	}, nil
}

func (s *onboardingService) GetOnboardingCards(ctx context.Context) ([]dto.OnboardingCardResponse, error) {
	list, err := s.onboardingRepo.ListCards(ctx)
	if err != nil {
		return nil, err
	}

	cards := make([]dto.OnboardingCardResponse, 0, len(list))
	for _, item := range list {
		card := dto.OnboardingCardResponse{
			ID:               item.ID,
			EmployeeID:       item.EmployeeID,
			EmployeeFullName: item.Employee.FullName,
			YearOfBirth:      item.Employee.YearOfBirth,
			Phone:            item.Employee.Phone,
			MentorID:         item.MentorID,
			Status:           item.Status,
			StartedAt:        item.StartedAt,
		}
		if item.Mentor != nil {
			card.MentorFullName = item.Mentor.FullName
		}
		cards = append(cards, card)
	}
	return cards, nil
}

func (s *onboardingService) GetOnboardingDetails(ctx context.Context, id uint) (*dto.OnboardingDetailsResponse, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}

	onboarding, tasks, welcomeProgress, trainingProgress, assessments, err := s.onboardingRepo.GetDetails(ctx, id)
	if err != nil {
		return nil, err
	}

	resp := &dto.OnboardingDetailsResponse{
		OnboardingCardResponse: dto.OnboardingCardResponse{
			ID:               onboarding.ID,
			EmployeeID:       onboarding.EmployeeID,
			EmployeeFullName: onboarding.Employee.FullName,
			YearOfBirth:      onboarding.Employee.YearOfBirth,
			Phone:            onboarding.Employee.Phone,
			MentorID:         onboarding.MentorID,
			Status:           onboarding.Status,
			StartedAt:        onboarding.StartedAt,
		},
		Tasks:            make([]dto.TaskItemResponse, 0, len(tasks)),
		WelcomeProgress:  make([]dto.WelcomeProgressResponse, 0, len(welcomeProgress)),
		TrainingProgress: make([]dto.TrainingProgressResponse, 0, len(trainingProgress)),
		Assessments:      make([]dto.MentorAssessmentItemResponse, 0, len(assessments)),
	}

	if onboarding.Mentor != nil {
		resp.MentorFullName = onboarding.Mentor.FullName
	}

	for _, t := range tasks {
		resp.Tasks = append(resp.Tasks, dto.TaskItemResponse{
			ID:             t.ID,
			Title:          t.Title,
			Description:    t.Description,
			Status:         t.Status,
			Deadline:       t.Deadline,
			
			CompletionDate: t.CompletionDate,
		})
	}

	for _, w := range welcomeProgress {
		item := dto.WelcomeProgressResponse{
			ID:               w.ID,
			WelcomeContentID: w.WelcomeContentID,
			CompletedStatus:  w.CompletedStatus,
			CompletionDate:   w.CompletionDate,
		}
		if w.WelcomeContent != nil {
			item.Topic = w.WelcomeContent.Topic
		}
		resp.WelcomeProgress = append(resp.WelcomeProgress, item)
	}

	for _, tp := range trainingProgress {
		item := dto.TrainingProgressResponse{
			ID:                 tp.ID,
			TrainingTemplateID: tp.TrainingTemplateID,
			CompletedStatus:    tp.CompletedStatus,
			Score:              tp.Score,
			CompletionDate:     tp.CompletionDate,
		}
		if tp.TrainingTemplate != nil {
			item.MaterialName = tp.TrainingTemplate.MaterialName
		}
		resp.TrainingProgress = append(resp.TrainingProgress, item)
	}

	for _, a := range assessments {
		resp.Assessments = append(resp.Assessments, dto.MentorAssessmentItemResponse{
			ID:             a.ID,
			Comment:        a.Comment,
			Decision:       a.Decision,
			AssessmentDate: a.AssessmentDate,
		})
	}

	return resp, nil
}