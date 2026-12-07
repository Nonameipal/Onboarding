package service

import (
	"context"
	"math"
	"time"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
	"Onboarding/internal/service/ports"
)

type onboardingService struct {
	directory      ports.EmployeeDirectory
	mentorRepo     ports.MentorRepository
	employeeRepo   ports.EmployeeRepository
	onboardingRepo ports.OnboardingRepository
	taskRepo       ports.TaskRepository
	assessmentRepo ports.MentorAssessmentRepository
	storage        ports.FileStorage
}

func NewOnboardingService(
	directory ports.EmployeeDirectory,
	mentorRepo ports.MentorRepository,
	employeeRepo ports.EmployeeRepository,
	onboardingRepo ports.OnboardingRepository,
	taskRepo ports.TaskRepository,
	assessmentRepo ports.MentorAssessmentRepository,
	storage ports.FileStorage,
) ports.OnboardingService {
	return &onboardingService{
		directory:      directory,
		mentorRepo:     mentorRepo,
		employeeRepo:   employeeRepo,
		onboardingRepo: onboardingRepo,
		taskRepo:       taskRepo,
		assessmentRepo: assessmentRepo,
		storage:        storage,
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

	// Initialize welcome & training progresses for this new employee
	_, _ = s.onboardingRepo.EnsureWelcomeProgress(ctx, emp.ID)
	_, _ = s.onboardingRepo.EnsureTrainingProgress(ctx, emp.ID)

	return &dto.OnboardingResponse{
		ID:         onboarding.ID,
		EmployeeID: onboarding.EmployeeID,
		MentorID:   onboarding.MentorID,
		StartedAt:  onboarding.StartedAt,
		Status:     onboarding.Status,
	}, nil
}

func (s *onboardingService) GetOnboardingCards(ctx context.Context, status string, mentorID *uint, search string) ([]dto.OnboardingCardResponse, error) {
	list, err := s.onboardingRepo.ListCards(ctx, status, mentorID, search)
	if err != nil {
		return nil, err
	}

	cards := make([]dto.OnboardingCardResponse, 0, len(list))
	for _, item := range list {
		wProgress, _ := s.onboardingRepo.EnsureWelcomeProgress(ctx, item.EmployeeID)
		tProgress, _ := s.onboardingRepo.EnsureTrainingProgress(ctx, item.EmployeeID)

		wPercent, _, _ := calculateProgress(wProgress, nil)
		tPercent, _, _ := calculateProgress(nil, tProgress)
		overall := calculateCombined(wProgress, tProgress)

		card := dto.OnboardingCardResponse{
			ID:              item.ID,
			EmployeeID:      item.EmployeeID,
			MentorID:        item.MentorID,
			Status:          item.Status,
			StartedAt:       item.StartedAt,
			WelcomePercent:  wPercent,
			TrainingPercent: tPercent,
			OverallProgress: overall,
			FinalTestPassed: item.FinalTestPassed,
			FinalTestDate:   item.FinalTestDate,
		}
		if item.Employee != nil {
			card.EmployeeFullName = item.Employee.FullName
			card.YearOfBirth = item.Employee.YearOfBirth
			card.Phone = item.Employee.Phone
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

	wPercent, wDone, wTotal := calculateProgress(welcomeProgress, nil)
	tPercent, tDone, tTotal := calculateProgress(nil, trainingProgress)
	overall := calculateCombined(welcomeProgress, trainingProgress)

	resp := &dto.OnboardingDetailsResponse{
		OnboardingCardResponse: dto.OnboardingCardResponse{
			ID:              onboarding.ID,
			EmployeeID:      onboarding.EmployeeID,
			MentorID:        onboarding.MentorID,
			Status:          onboarding.Status,
			StartedAt:       onboarding.StartedAt,
			WelcomePercent:  wPercent,
			TrainingPercent: tPercent,
			OverallProgress: overall,
			FinalTestPassed: onboarding.FinalTestPassed,
			FinalTestDate:   onboarding.FinalTestDate,
		},
		WelcomePercent:    wPercent,
		WelcomeCompleted:  wDone,
		WelcomeTotal:      wTotal,
		TrainingPercent:   tPercent,
		TrainingCompleted: tDone,
		TrainingTotal:     tTotal,
		OverallProgress:   overall,
		Tasks:             make([]dto.TaskItemResponse, 0, len(tasks)),
		WelcomeProgress:   make([]dto.WelcomeProgressResponse, 0, len(welcomeProgress)),
		TrainingProgress:  make([]dto.TrainingProgressResponse, 0, len(trainingProgress)),
		Assessments:       make([]dto.MentorAssessmentItemResponse, 0, len(assessments)),
	}
	if onboarding.Employee != nil {
		resp.EmployeeFullName = onboarding.Employee.FullName
		resp.YearOfBirth = onboarding.Employee.YearOfBirth
		resp.Phone = onboarding.Employee.Phone
	}
	if onboarding.Mentor != nil {
		resp.MentorFullName = onboarding.Mentor.FullName
	}

	for _, t := range tasks {
		item := dto.TaskItemResponse{
			ID:             t.ID,
			Title:          t.Title,
			Description:    t.Description,
			Status:         t.Status,
			Deadline:       t.Deadline,
			CuratorID:      t.CuratorID,
			CompletionDate: t.CompletionDate,
		}
		if t.Curator != nil {
			item.CuratorFullName = t.Curator.FullName
		} else if t.CuratorID != nil && *t.CuratorID != 0 {
			if mentor, err := s.mentorRepo.GetByID(ctx, *t.CuratorID); err == nil {
				item.CuratorFullName = mentor.FullName
			}
		}
		resp.Tasks = append(resp.Tasks, item)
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
			item.Content = w.WelcomeContent.Content
			item.FileName = w.WelcomeContent.FileName
			item.FileFormat = w.WelcomeContent.FileFormat
			item.FilePath = w.WelcomeContent.FilePath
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
			item.Description = tp.TrainingTemplate.Description
			item.FileName = tp.TrainingTemplate.FileName
			item.FileFormat = tp.TrainingTemplate.FileFormat
			item.FilePath = tp.TrainingTemplate.FilePath
			item.IsRequired = tp.TrainingTemplate.IsRequired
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

func calculateProgress(welcome []domain.WelcomeProgress, training []domain.TrainingProgress) (percent int, completed int, total int) {
	if welcome != nil {
		total = len(welcome)
		for _, w := range welcome {
			if w.CompletedStatus == "Пройден" {
				completed++
			}
		}
	} else if training != nil {
		total = len(training)
		for _, t := range training {
			if t.CompletedStatus == "Пройден" {
				completed++
			}
		}
	}

	if total == 0 {
		return 0, 0, 0
	}

	percent = int(math.Round(float64(completed) / float64(total) * 100))
	return percent, completed, total
}

func calculateCombined(welcome []domain.WelcomeProgress, training []domain.TrainingProgress) int {
	total := len(welcome) + len(training)
	if total == 0 {
		return 0
	}
	done := 0
	for _, w := range welcome {
		if w.CompletedStatus == "Пройден" {
			done++
		}
	}
	for _, t := range training {
		if t.CompletedStatus == "Пройден" {
			done++
		}
	}
	return int(math.Round(float64(done) / float64(total) * 100))
}

func (s *onboardingService) UpdateOnboarding(ctx context.Context, id uint, req dto.UpdateOnboardingRequest) (*dto.OnboardingDetailsResponse, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}

	onboarding, err := s.onboardingRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.PlannedEndDate != nil {
		onboarding.PlannedEndDate = req.PlannedEndDate
	}

	if req.MentorID != nil && *req.MentorID != 0 {
		mentor, err := s.mentorRepo.GetByID(ctx, *req.MentorID)
		if err != nil {
			return nil, err
		}

		onboarding.MentorID = req.MentorID
		onboarding.Mentor = mentor

		emp, _ := s.employeeRepo.GetByID(ctx, onboarding.EmployeeID)
		if emp != nil {
			emp.MentorID = req.MentorID
			_ = s.employeeRepo.Update(ctx, emp)
		}
	}

	if err := s.onboardingRepo.Update(ctx, onboarding); err != nil {
		return nil, err
	}

	return s.GetOnboardingDetails(ctx, id)
}

func (s *onboardingService) DeleteOnboarding(ctx context.Context, id uint) error {
	if id == 0 {
		return errs.ErrInvalidInput
	}
	return s.onboardingRepo.Delete(ctx, id)
}
