package repository

import (
	"context"
	"errors"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
	"Onboarding/internal/service/ports"

	"gorm.io/gorm"
)

type taskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) ports.TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(ctx context.Context, task *domain.Task) error {
	return r.db.WithContext(ctx).Create(task).Error
}

func (r *taskRepository) GetByID(ctx context.Context, id uint) (*domain.Task, error) {
	var task domain.Task
	err := r.db.WithContext(ctx).
		Where("id = ?", id).
		First(&task).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrTaskNotFound
		}
		return nil, err
	}
	return &task, nil
}

func (r *taskRepository) Update(ctx context.Context, task *domain.Task) error {
	return r.db.WithContext(ctx).Save(task).Error
}

func (r *taskRepository) Delete(ctx context.Context, id uint) error {
	result := r.db.WithContext(ctx).Delete(&domain.Task{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errs.ErrTaskNotFound
	}
	return nil
}

func (r *taskRepository) ListByOnboardingID(ctx context.Context, onboardingID uint) ([]domain.Task, error) {
	var tasks []domain.Task
	err := r.db.WithContext(ctx).
		Where("onboarding_id = ?", onboardingID).
		Order("creation_date DESC").
		Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (r *taskRepository) CountByOnboardingID(ctx context.Context, onboardingID uint) (total int64, completed int64, err error) {
	if err = r.db.WithContext(ctx).
		Model(&domain.Task{}).
		Where("onboarding_id = ?", onboardingID).
		Count(&total).Error; err != nil {
		return 0, 0, err
	}

	if err = r.db.WithContext(ctx).
		Model(&domain.Task{}).
		Where("onboarding_id = ? AND (completion_date IS NOT NULL OR status IN (?, ?))",
			onboardingID, "Выполнена", "Завершена").
		Count(&completed).Error; err != nil {
		return 0, 0, err
	}

	return total, completed, nil
}
