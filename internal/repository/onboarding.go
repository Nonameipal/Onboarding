package repository

import (
	"context"
	"errors"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
	"Onboarding/internal/service/ports"

	"gorm.io/gorm"
)

type onboardingRepository struct {
	db *gorm.DB
}

func NewOnboardingRepository(db *gorm.DB) ports.OnboardingRepository {
	return &onboardingRepository{db: db}
}

func (r *onboardingRepository) Create(ctx context.Context, onboarding *domain.Onboarding) error {
	return r.db.WithContext(ctx).Create(onboarding).Error
}

func (r *onboardingRepository) GetByID(ctx context.Context, id uint) (*domain.Onboarding, error) {
	var onboarding domain.Onboarding
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("Mentor").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&onboarding).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrOnboardingNotFound
		}
		return nil, err
	}
	return &onboarding, nil
}

func (r *onboardingRepository) GetByEmployeeID(ctx context.Context, employeeID uint) (*domain.Onboarding, error) {
	var onboarding domain.Onboarding
	err := r.db.WithContext(ctx).
		Where("employee_id = ? AND deleted_at IS NULL", employeeID).
		First(&onboarding).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &onboarding, nil
}

func (r *onboardingRepository) ListCards(ctx context.Context) ([]domain.Onboarding, error) {
	var onboardings []domain.Onboarding
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("Mentor").
		Where("deleted_at IS NULL").
		Order("started_at DESC").
		Find(&onboardings).Error
	if err != nil {
		return nil, err
	}
	return onboardings, nil
}

func (r *onboardingRepository) GetDetails(ctx context.Context, id uint) (*domain.Onboarding, []domain.Task, []domain.WelcomeProgress, []domain.TrainingProgress, []domain.MentorAssessment, error) {
	onboarding, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}

	var tasks []domain.Task
	_ = r.db.WithContext(ctx).
		Where("onboarding_id = ?", id).
		Order("creation_date DESC").
		Find(&tasks).Error

	var welcomeProgress []domain.WelcomeProgress
	_ = r.db.WithContext(ctx).
		Preload("WelcomeContent").
		Where("employee_id = ?", onboarding.EmployeeID).
		Find(&welcomeProgress).Error

	var trainingProgress []domain.TrainingProgress
	_ = r.db.WithContext(ctx).
		Preload("TrainingTemplate").
		Where("employee_id = ?", onboarding.EmployeeID).
		Find(&trainingProgress).Error

	var assessments []domain.MentorAssessment
	_ = r.db.WithContext(ctx).
		Where("onboarding_id = ? AND deleted_at IS NULL", id).
		Order("assessment_date DESC").
		Find(&assessments).Error

	return onboarding, tasks, welcomeProgress, trainingProgress, assessments, nil
} 


