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

func (r *onboardingRepository) EnsureWelcomeProgress(ctx context.Context, employeeID uint) ([]domain.WelcomeProgress, error) {
	var contents []domain.WelcomeContent
	if err := r.db.WithContext(ctx).Where("deleted_at IS NULL").Order("id ASC").Find(&contents).Error; err != nil {
		return nil, err
	}

	var existing []domain.WelcomeProgress
	if err := r.db.WithContext(ctx).Where("employee_id = ?", employeeID).Find(&existing).Error; err != nil {
		return nil, err
	}

	existingMap := make(map[uint]domain.WelcomeProgress, len(existing))
	for _, wp := range existing {
		existingMap[wp.WelcomeContentID] = wp
	}

	for _, c := range contents {
		if _, found := existingMap[c.ID]; !found {
			newWP := domain.WelcomeProgress{
				EmployeeID:       employeeID,
				WelcomeContentID: c.ID,
				CompletedStatus:  "Не пройден",
			}
			_ = r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&newWP).Error
		}
	}

	var result []domain.WelcomeProgress
	err := r.db.WithContext(ctx).
		Preload("WelcomeContent").
		Joins("JOIN welcome_contents ON welcome_contents.id = welcome_progresses.welcome_content_id AND welcome_contents.deleted_at IS NULL").
		Where("welcome_progresses.employee_id = ?", employeeID).
		Order("welcome_progresses.welcome_content_id ASC").
		Find(&result).Error
	return result, err
}

func (r *onboardingRepository) ToggleWelcomeProgress(ctx context.Context, employeeID uint, welcomeContentID uint) (*domain.WelcomeProgress, error) {
	var content domain.WelcomeContent
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", welcomeContentID).First(&content).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrWelcomeContentNotFound
		}
		return nil, err
	}

	var wp domain.WelcomeProgress
	err := r.db.WithContext(ctx).
		Where("employee_id = ? AND welcome_content_id = ?", employeeID, welcomeContentID).
		First(&wp).Error

	now := time.Now()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		wp = domain.WelcomeProgress{
			EmployeeID:       employeeID,
			WelcomeContentID: welcomeContentID,
			CompletedStatus:  "Пройден",
			CompletionDate:   &now,
		}
		if err := r.db.WithContext(ctx).Create(&wp).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else {
		if wp.CompletedStatus == "Пройден" {
			wp.CompletedStatus = "Не пройден"
			wp.CompletionDate = nil
		} else {
			wp.CompletedStatus = "Пройден"
			wp.CompletionDate = &now
		}
		if err := r.db.WithContext(ctx).Save(&wp).Error; err != nil {
			return nil, err
		}
	}
	wp.WelcomeContent = &content
	return &wp, nil
}
func (r *onboardingRepository) CreateWelcomeContent(ctx context.Context, content *domain.WelcomeContent) error {
	return r.db.WithContext(ctx).Create(content).Error
}

func (r *onboardingRepository) GetWelcomeContentByID(ctx context.Context, id uint) (*domain.WelcomeContent, error) {
	var content domain.WelcomeContent
	err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&content).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errs.ErrWelcomeContentNotFound
	}
	return &content, err
}

// UpdateWelcomeContent сохраняет все поля, включая пустые (Updates со struct пустые пропускает).
func (r *onboardingRepository) UpdateWelcomeContent(ctx context.Context, content *domain.WelcomeContent) error {
	res := r.db.WithContext(ctx).Model(&domain.WelcomeContent{}).
		Where("id = ? AND deleted_at IS NULL", content.ID).
		Updates(map[string]interface{}{
			"topic":       content.Topic,
			"content":     content.Content,
			"file_name":   content.FileName,
			"file_format": content.FileFormat,
			"file_path":   content.FilePath,
			"updated_at":  time.Now(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errs.ErrWelcomeContentNotFound
	}
	return nil
}

func (r *onboardingRepository) DeleteWelcomeContent(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Model(&domain.WelcomeContent{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", time.Now())
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errs.ErrWelcomeContentNotFound
	}
	return nil
}

func (r *onboardingRepository) ListWelcomeContents(ctx context.Context) ([]domain.WelcomeContent, error) {
	var contents []domain.WelcomeContent
	err := r.db.WithContext(ctx).
		Where("deleted_at IS NULL").
		Order("id ASC").
		Find(&contents).Error
	return contents, err
}
