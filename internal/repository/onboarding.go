package repository

import (
	"context"
	"errors"
	"time"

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

func (r *onboardingRepository) GetFinalTestQuestions(ctx context.Context) ([]domain.Question, error) {
	var questions []domain.Question
	err := r.db.WithContext(ctx).Preload("Options").Find(&questions).Error
	return questions, err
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

func (r *onboardingRepository) Update(ctx context.Context, onboarding *domain.Onboarding) error {
	if onboarding == nil || onboarding.ID == 0 {
		return errs.ErrInvalidInput
	}
	return r.db.WithContext(ctx).Model(onboarding).Updates(map[string]interface{}{
		"status":            onboarding.Status,
		"planned_end_date":  onboarding.PlannedEndDate,
		"actual_end_date":   onboarding.ActualEndDate,
		"extended_deadline": onboarding.ExtendedDeadline,
		"final_test_passed": onboarding.FinalTestPassed,
		"final_test_date":   onboarding.FinalTestDate,
		"updated_at":        onboarding.UpdatedAt,
	}).Error
}

func (r *onboardingRepository) ListCards(ctx context.Context, status string, mentorID *uint, search string) ([]domain.Onboarding, error) {
	query := r.db.WithContext(ctx).Preload("Employee").Preload("Mentor").
		Joins("LEFT JOIN employees ON employees.id = onboardings.employee_id").
		Where("onboardings.deleted_at IS NULL")

	if status != "" {
		query = query.Where("onboardings.status = ?", status)
	}
	if mentorID != nil && *mentorID != 0 {
		query = query.Where("onboardings.mentor_id = ?", mentorID)
	}
	if search != "" {
		query = query.Where("employees.full_name ILIKE ?", "%"+search+"%")
	}

	var onboardings []domain.Onboarding
	err := query.Order("onboardings.started_at DESC").Find(&onboardings).Error
	return onboardings, err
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

	welcomeProgress, _ := r.EnsureWelcomeProgress(ctx, onboarding.EmployeeID)
	trainingProgress, _ := r.EnsureTrainingProgress(ctx, onboarding.EmployeeID)

	var assessments []domain.MentorAssessment
	_ = r.db.WithContext(ctx).
		Where("onboarding_id = ? AND deleted_at IS NULL", id).
		Order("assessment_date DESC").
		Find(&assessments).Error

	return onboarding, tasks, welcomeProgress, trainingProgress, assessments, nil
}

func (r *onboardingRepository) Delete(ctx context.Context, id uint) error {
	now := time.Now()
	res := r.db.WithContext(ctx).Model(&domain.Onboarding{}).
		Where("id = ? AND deleted_at IS NULL", id).Update("deleted_at", &now)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errs.ErrOnboardingNotFound
	}
	return nil
}

func (r *onboardingRepository) CreateQuestion(ctx context.Context, question *domain.Question) error {
	return r.db.WithContext(ctx).Create(question).Error
}

func (r *onboardingRepository) UpdateQuestion(ctx context.Context, question *domain.Question) error {
	// Delete old options
	if err := r.db.WithContext(ctx).Where("question_id = ?", question.ID).Delete(&domain.Option{}).Error; err != nil {
		return err
	}
	// Update question text
	if err := r.db.WithContext(ctx).Model(&domain.Question{}).Where("id = ?", question.ID).Update("text", question.Text).Error; err != nil {
		return err
	}
	// Create new options
	for i := range question.Options {
		question.Options[i].QuestionID = question.ID
		if err := r.db.WithContext(ctx).Create(&question.Options[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *onboardingRepository) DeleteQuestion(ctx context.Context, id uint) error {
	// Delete options first
	if err := r.db.WithContext(ctx).Where("question_id = ?", id).Delete(&domain.Option{}).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&domain.Question{}).Error
}
