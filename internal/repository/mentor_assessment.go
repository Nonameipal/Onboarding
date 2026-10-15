package repository

import (
	"context"
	"errors"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
	"Onboarding/internal/service/ports"

	"gorm.io/gorm"
)

type mentorAssessmentRepository struct {
	db *gorm.DB
}

func NewMentorAssessmentRepository(db *gorm.DB) ports.MentorAssessmentRepository {
	return &mentorAssessmentRepository{db: db}
}

func (r *mentorAssessmentRepository) Create(ctx context.Context, assessment *domain.MentorAssessment) error {
	return r.db.WithContext(ctx).Create(assessment).Error
}

func (r *mentorAssessmentRepository) GetByOnboardingID(ctx context.Context, onboardingID uint) ([]domain.MentorAssessment, error) {
	var assessments []domain.MentorAssessment
	err := r.db.WithContext(ctx).
		Preload("Mentor").
		Where("onboarding_id = ? AND deleted_at IS NULL", onboardingID).
		Order("assessment_date DESC").
		Find(&assessments).Error
	if err != nil {
		return nil, err
	}
	return assessments, nil
}

func (r *mentorAssessmentRepository) GetLatestByOnboardingID(ctx context.Context, onboardingID uint) (*domain.MentorAssessment, error) {
	var assessment domain.MentorAssessment
	err := r.db.WithContext(ctx).
		Preload("Mentor").
		Where("onboarding_id = ? AND deleted_at IS NULL", onboardingID).
		Order("assessment_date DESC").
		First(&assessment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrAssessmentNotFound
		}
		return nil, err
	}
	return &assessment, nil
}

