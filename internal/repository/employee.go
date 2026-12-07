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

type employeeRepository struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) ports.EmployeeRepository {
	return &employeeRepository{db: db}
}

func (r *employeeRepository) Create(ctx context.Context, employee *domain.Employee) error {
	return r.db.WithContext(ctx).Create(employee).Error
}

func (r *employeeRepository) GetByID(ctx context.Context, id uint) (*domain.Employee, error) {
	var employee domain.Employee
	err := r.db.WithContext(ctx).
		Preload("Mentor").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&employee).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrEmployeeNotFound
		}
		return nil, err
	}
	return &employee, nil
}

// GetByAOEmployeeID ищет новичка по ID сотрудника ActiveOne, включая удалённых.
func (r *employeeRepository) GetByAOEmployeeID(ctx context.Context, aoEmployeeID int64) (*domain.Employee, error) {
	var employee domain.Employee
	err := r.db.WithContext(ctx).
		Preload("Mentor").
		Where("ao_employee_id = ?", aoEmployeeID).
		First(&employee).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrEmployeeNotFound
		}
		return nil, err
	}
	return &employee, nil
}

func (r *employeeRepository) List(ctx context.Context, status string) ([]domain.Employee, error) {
	var employees []domain.Employee
	err := r.db.WithContext(ctx).
		Preload("Mentor").
		Scopes(byListStatus(status)).
		Order("id DESC").
		Find(&employees).Error
	if err != nil {
		return nil, err
	}
	return employees, nil
}

func (r *employeeRepository) Update(ctx context.Context, employee *domain.Employee) error {
	return r.db.WithContext(ctx).Save(employee).Error
}

func (r *employeeRepository) Delete(ctx context.Context, id uint) error {
	now := time.Now()
	res := r.db.WithContext(ctx).Model(&domain.Employee{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]interface{}{
			"deleted_at": &now,
			"is_active":  false,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errs.ErrEmployeeNotFound
	}
	return nil
}

func (r *employeeRepository) Restore(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Model(&domain.Employee{}).Where("id = ?", id).
		Updates(map[string]interface{}{"deleted_at": nil, "is_active": true}).Error
}

func (r *employeeRepository) HasActiveByMentorID(ctx context.Context, mentorID uint) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Employee{}).
		Where("mentor_id = ? AND deleted_at IS NULL AND is_active = true", mentorID).Count(&count).Error
	return count > 0, err
}
