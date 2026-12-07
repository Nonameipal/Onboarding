package repository

import (
	"context"
	"errors"
	"time"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *onboardingRepository) EnsureTrainingProgress(ctx context.Context, employeeID uint) ([]domain.TrainingProgress, error) {
	var templates []domain.TrainingTemplate
	if err := r.db.WithContext(ctx).Where("deleted_at IS NULL").Order("order_number ASC, id ASC").Find(&templates).Error; err != nil {
		return nil, err
	}

	var existing []domain.TrainingProgress
	if err := r.db.WithContext(ctx).Where("employee_id = ?", employeeID).Find(&existing).Error; err != nil {
		return nil, err
	}

	existingMap := make(map[uint]domain.TrainingProgress, len(existing))
	for _, tp := range existing {
		existingMap[tp.TrainingTemplateID] = tp
	}

	for _, t := range templates {
		if _, found := existingMap[t.ID]; !found {
			newTP := domain.TrainingProgress{
				EmployeeID:         employeeID,
				TrainingTemplateID: t.ID,
				CompletedStatus:    "Не пройден",
			}
			_ = r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&newTP).Error
		}
	}

	var result []domain.TrainingProgress
	err := r.db.WithContext(ctx).
		Preload("TrainingTemplate").
		Joins("JOIN training_templates ON training_templates.id = training_progresses.training_template_id AND training_templates.deleted_at IS NULL").
		Where("training_progresses.employee_id = ?", employeeID).
		Order("training_progresses.training_template_id ASC").
		Find(&result).Error
	return result, err
}

func (r *onboardingRepository) ToggleTrainingProgress(ctx context.Context, employeeID uint, trainingTemplateID uint) (*domain.TrainingProgress, error) {
	var template domain.TrainingTemplate
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", trainingTemplateID).First(&template).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrTrainingTemplateNotFound
		}
		return nil, err
	}

	var tp domain.TrainingProgress
	err := r.db.WithContext(ctx).
		Where("employee_id = ? AND training_template_id = ?", employeeID, trainingTemplateID).
		First(&tp).Error

	now := time.Now()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		tp = domain.TrainingProgress{
			EmployeeID:         employeeID,
			TrainingTemplateID: trainingTemplateID,
			CompletedStatus:    "Пройден",
			CompletionDate:     &now,
		}
		if err := r.db.WithContext(ctx).Create(&tp).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else {
		if tp.CompletedStatus == "Пройден" {
			tp.CompletedStatus = "Не пройден"
			tp.CompletionDate = nil
		} else {
			tp.CompletedStatus = "Пройден"
			tp.CompletionDate = &now
		}
		if err := r.db.WithContext(ctx).Save(&tp).Error; err != nil {
			return nil, err
		}
	}

	tp.TrainingTemplate = &template
	return &tp, nil
}

func (r *onboardingRepository) CreateTrainingTemplate(ctx context.Context, template *domain.TrainingTemplate) error {
	return r.db.WithContext(ctx).Create(template).Error
}

func (r *onboardingRepository) GetTrainingTemplateByID(ctx context.Context, id uint) (*domain.TrainingTemplate, error) {
	var template domain.TrainingTemplate
	err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&template).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errs.ErrTrainingTemplateNotFound
	}
	return &template, err
}

// UpdateTrainingTemplate сохраняет все поля, включая пустые и false.
func (r *onboardingRepository) UpdateTrainingTemplate(ctx context.Context, template *domain.TrainingTemplate) error {
	res := r.db.WithContext(ctx).Model(&domain.TrainingTemplate{}).
		Where("id = ? AND deleted_at IS NULL", template.ID).
		Updates(map[string]interface{}{
			"material_name": template.MaterialName,
			"description":   template.Description,
			"file_name":     template.FileName,
			"file_format":   template.FileFormat,
			"file_path":     template.FilePath,
			"is_required":   template.IsRequired,
			"order_number":  template.OrderNumber,
			"updated_at":    time.Now(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errs.ErrTrainingTemplateNotFound
	}
	return nil
}

func (r *onboardingRepository) DeleteTrainingTemplate(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Model(&domain.TrainingTemplate{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", time.Now())
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errs.ErrTrainingTemplateNotFound
	}
	return nil
}

func (r *onboardingRepository) ListTrainingTemplates(ctx context.Context) ([]domain.TrainingTemplate, error) {
	var templates []domain.TrainingTemplate
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Order("order_number ASC, id ASC").
		Find(&templates).Error
	return templates, err
}
