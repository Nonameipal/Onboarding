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

type mentorRepository struct {
	db *gorm.DB
}

func NewMentorRepository(db *gorm.DB) ports.MentorRepository {
	return &mentorRepository{db: db}
}

func (r *mentorRepository) List(ctx context.Context, status string) ([]domain.Mentor, error) {
	var mentors []domain.Mentor
	err := r.db.WithContext(ctx).
		Scopes(byListStatus(status)).
		Order("full_name ASC").
		Find(&mentors).Error
	if err != nil {
		return nil, err
	}
	return mentors, nil
}

func (r *mentorRepository) GetByID(ctx context.Context, id uint) (*domain.Mentor, error) {
	var mentor domain.Mentor
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&mentor).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrMentorNotFound
		}
		return nil, err
	}
	return &mentor, nil
}

// GetByAOEmployeeID ищет наставника по ID сотрудника ActiveOne, включая удалённых.
func (r *mentorRepository) GetByAOEmployeeID(ctx context.Context, aoEmployeeID int64) (*domain.Mentor, error) {
	var mentor domain.Mentor
	err := r.db.WithContext(ctx).
		Where("ao_employee_id = ?", aoEmployeeID).
		First(&mentor).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrMentorNotFound
		}
		return nil, err
	}
	return &mentor, nil
}

func (r *mentorRepository) Create(ctx context.Context, mentor *domain.Mentor) error {
	return r.db.WithContext(ctx).Create(mentor).Error
}

func (r *mentorRepository) Update(ctx context.Context, mentor *domain.Mentor) error {
	return r.db.WithContext(ctx).Save(mentor).Error
}

func (r *mentorRepository) Delete(ctx context.Context, id uint) error {
	now := time.Now()
	res := r.db.WithContext(ctx).Model(&domain.Mentor{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", &now)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errs.ErrMentorNotFound
	}
	return nil
}

func (r *mentorRepository) Restore(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&domain.Mentor{}).Where("id=?", id).
		Updates(map[string]interface{}{"deleted_at": nil}).Error
}
