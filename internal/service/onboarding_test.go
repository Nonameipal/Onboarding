package service

import (
	"context"
	"testing"
	"time"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

func TestCalculateProgress(t *testing.T) {
	t.Run("empty welcome list returns 0%", func(t *testing.T) {
		pct, done, total := calculateProgress(nil, nil)
		if pct != 0 || done != 0 || total != 0 {
			t.Errorf("expected 0, 0, 0, got %d, %d, %d", pct, done, total)
		}
	})

	t.Run("0% completed when all uncompleted", func(t *testing.T) {
		welcome := []domain.WelcomeProgress{
			{CompletedStatus: "Не пройден"},
			{CompletedStatus: "Не пройден"},
		}
		pct, done, total := calculateProgress(welcome, nil)
		if pct != 0 || done != 0 || total != 2 {
			t.Errorf("expected 0%% (0/2), got %d%% (%d/%d)", pct, done, total)
		}
	})

	t.Run("partial progress rounding", func(t *testing.T) {
		// 1 out of 3 = 33%
		welcome := []domain.WelcomeProgress{
			{CompletedStatus: "Пройден"},
			{CompletedStatus: "Не пройден"},
			{CompletedStatus: "Не пройден"},
		}
		pct, done, total := calculateProgress(welcome, nil)
		if pct != 33 || done != 1 || total != 3 {
			t.Errorf("expected 33%% (1/3), got %d%% (%d/%d)", pct, done, total)
		}

		// 2 out of 3 = 67%
		welcome[1].CompletedStatus = "Пройден"
		pct, done, total = calculateProgress(welcome, nil)
		if pct != 67 || done != 2 || total != 3 {
			t.Errorf("expected 67%% (2/3), got %d%% (%d/%d)", pct, done, total)
		}
	})

	t.Run("100% completed", func(t *testing.T) {
		welcome := []domain.WelcomeProgress{
			{CompletedStatus: "Пройден"},
			{CompletedStatus: "Пройден"},
		}
		pct, done, total := calculateProgress(welcome, nil)
		if pct != 100 || done != 2 || total != 2 {
			t.Errorf("expected 100%% (2/2), got %d%% (%d/%d)", pct, done, total)
		}
	})

	t.Run("training progress calculation", func(t *testing.T) {
		trainings := []domain.TrainingProgress{
			{CompletedStatus: "Пройден"},
			{CompletedStatus: "Не пройден"},
			{CompletedStatus: "Не пройден"},
			{CompletedStatus: "Не пройден"},
		}
		pct, done, total := calculateProgress(nil, trainings)
		if pct != 25 || done != 1 || total != 4 {
			t.Errorf("expected 25%% (1/4), got %d%% (%d/%d)", pct, done, total)
		}
	})
}

func TestCalculateCombined(t *testing.T) {
	t.Run("empty combined returns 0", func(t *testing.T) {
		overall := calculateCombined(nil, nil)
		if overall != 0 {
			t.Errorf("expected 0, got %d", overall)
		}
	})

	t.Run("combined progress calculation", func(t *testing.T) {
		welcome := []domain.WelcomeProgress{
			{CompletedStatus: "Пройден"},
			{CompletedStatus: "Пройден"},
			{CompletedStatus: "Не пройден"},
		} // 2 of 3
		training := []domain.TrainingProgress{
			{CompletedStatus: "Пройден"},
			{CompletedStatus: "Не пройден"},
		} // 1 of 2

		// Total = 3 completed out of 5 = 60%
		overall := calculateCombined(welcome, training)
		if overall != 60 {
			t.Errorf("expected 60%%, got %d%%", overall)
		}
	})
}

// Mock repositories for service unit testing
type mockRepo struct {
	onboardings map[uint]*domain.Onboarding
	welcome     map[uint][]domain.WelcomeProgress
	trainings   map[uint][]domain.TrainingProgress
}

func (m *mockRepo) Create(ctx context.Context, onboarding *domain.Onboarding) error { return nil }
func (m *mockRepo) GetByID(ctx context.Context, id uint) (*domain.Onboarding, error) {
	if ob, ok := m.onboardings[id]; ok {
		return ob, nil
	}
	return nil, errs.ErrOnboardingNotFound
}
func (m *mockRepo) GetByEmployeeID(ctx context.Context, employeeID uint) (*domain.Onboarding, error) {
	return nil, nil
}
func (m *mockRepo) ListCards(ctx context.Context) ([]domain.Onboarding, error) {
	return nil, nil
}
func (m *mockRepo) GetDetails(ctx context.Context, id uint) (*domain.Onboarding, []domain.Task, []domain.WelcomeProgress, []domain.TrainingProgress, []domain.MentorAssessment, error) {
	ob, err := m.GetByID(ctx, id)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}
	return ob, nil, m.welcome[ob.EmployeeID], m.trainings[ob.EmployeeID], nil, nil
}
func (m *mockRepo) EnsureWelcomeProgress(ctx context.Context, employeeID uint) ([]domain.WelcomeProgress, error) {
	return m.welcome[employeeID], nil
}
func (m *mockRepo) ToggleWelcomeProgress(ctx context.Context, employeeID uint, welcomeContentID uint) (*domain.WelcomeProgress, error) {
	list := m.welcome[employeeID]
	for i := range list {
		if list[i].WelcomeContentID == welcomeContentID {
			if list[i].CompletedStatus == "Пройден" {
				list[i].CompletedStatus = "Не пройден"
				list[i].CompletionDate = nil
			} else {
				list[i].CompletedStatus = "Пройден"
				now := time.Now()
				list[i].CompletionDate = &now
			}
			return &list[i], nil
		}
	}
	return nil, errs.ErrWelcomeContentNotFound
}
func (m *mockRepo) CreateWelcomeContent(ctx context.Context, content *domain.WelcomeContent) error {
	content.ID = 99
	return nil
}
func (m *mockRepo) EnsureTrainingProgress(ctx context.Context, employeeID uint) ([]domain.TrainingProgress, error) {
	return m.trainings[employeeID], nil
}
func (m *mockRepo) ToggleTrainingProgress(ctx context.Context, employeeID uint, trainingTemplateID uint) (*domain.TrainingProgress, error) {
	list := m.trainings[employeeID]
	for i := range list {
		if list[i].TrainingTemplateID == trainingTemplateID {
			if list[i].CompletedStatus == "Пройден" {
				list[i].CompletedStatus = "Не пройден"
				list[i].CompletionDate = nil
			} else {
				list[i].CompletedStatus = "Пройден"
				now := time.Now()
				list[i].CompletionDate = &now
			}
			return &list[i], nil
		}
	}
	return nil, errs.ErrTrainingTemplateNotFound
}
func (m *mockRepo) CreateTrainingTemplate(ctx context.Context, template *domain.TrainingTemplate) error {
	template.ID = 88
	return nil
}
func (m *mockRepo) SeedInitialData(ctx context.Context) error { return nil }

func TestServiceValidation(t *testing.T) {
	repo := &mockRepo{
		onboardings: map[uint]*domain.Onboarding{
			1: {ID: 1, EmployeeID: 10, Status: "Онбординг запущен"},
		},
		welcome: map[uint][]domain.WelcomeProgress{
			10: {
				{ID: 1, EmployeeID: 10, WelcomeContentID: 1, CompletedStatus: "Не пройден"},
			},
		},
		trainings: map[uint][]domain.TrainingProgress{
			10: {
				{ID: 1, EmployeeID: 10, TrainingTemplateID: 1, CompletedStatus: "Не пройден"},
			},
		},
	}

	svc := NewOnboardingService(nil, nil, repo)
	ctx := context.Background()

	t.Run("GetWelcomeSection with invalid ID", func(t *testing.T) {
		_, err := svc.GetWelcomeSection(ctx, 0)
		if err != errs.ErrInvalidInput {
			t.Errorf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("GetWelcomeSection with non-existent onboarding", func(t *testing.T) {
		_, err := svc.GetWelcomeSection(ctx, 999)
		if err != errs.ErrOnboardingNotFound {
			t.Errorf("expected ErrOnboardingNotFound, got %v", err)
		}
	})

	t.Run("ToggleWelcomeProgress toggles back and forth deterministically", func(t *testing.T) {
		// First toggle: to completed
		res1, err := svc.ToggleWelcomeProgress(ctx, 1, 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res1.CompletedStatus != "Пройден" || res1.Percent != 100 {
			t.Errorf("expected Пройден and 100%%, got %s and %d%%", res1.CompletedStatus, res1.Percent)
		}

		// Second toggle: back to uncompleted
		res2, err := svc.ToggleWelcomeProgress(ctx, 1, 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res2.CompletedStatus != "Не пройден" || res2.Percent != 0 {
			t.Errorf("expected Не пройден and 0%%, got %s and %d%%", res2.CompletedStatus, res2.Percent)
		}
	})

	t.Run("CreateWelcomeContent empty topic validation", func(t *testing.T) {
		_, err := svc.CreateWelcomeContent(ctx, dto.CreateWelcomeContentRequest{Topic: "   "})
		if err != errs.ErrInvalidInput {
			t.Errorf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("AddTrainingMaterial empty material name validation", func(t *testing.T) {
		_, err := svc.AddTrainingMaterial(ctx, 1, dto.CreateTrainingMaterialRequest{MaterialName: ""})
		if err != errs.ErrInvalidInput {
			t.Errorf("expected ErrInvalidInput, got %v", err)
		}
	})

	t.Run("AddTrainingMaterial with non-existent onboarding", func(t *testing.T) {
		_, err := svc.AddTrainingMaterial(ctx, 999, dto.CreateTrainingMaterialRequest{MaterialName: "Go Advanced"})
		if err != errs.ErrOnboardingNotFound {
			t.Errorf("expected ErrOnboardingNotFound, got %v", err)
		}
	})
}
