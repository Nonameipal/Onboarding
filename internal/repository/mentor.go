package repository

import (
	"context"
	"errors"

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

func (r *mentorRepository) List(ctx context.Context) ([]domain.Mentor, error) {
	var mentors []domain.Mentor
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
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
