package repository

import (
	"context"
	"errors"
	"strings"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
	"Onboarding/internal/service/ports"

	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) ports.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Search(ctx context.Context, query string, limit int) ([]domain.User, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	query = strings.TrimSpace(query)
	var users []domain.User

	dbQuery := r.db.WithContext(ctx)
	if query != "" {
		pattern := "%" + query + "%"
		dbQuery = dbQuery.Where(
			"login ILIKE ? OR full_name ILIKE ? OR email ILIKE ? OR phone ILIKE ?",
			pattern, pattern, pattern, pattern,
		)
	}

	err := dbQuery.Limit(limit).Find(&users).Error
	if err != nil {
		// Fallback if schema has username or other variations
		if query != "" {
			pattern := "%" + query + "%"
			fallbackErr := r.db.WithContext(ctx).
				Where("username ILIKE ? OR email ILIKE ?", pattern, pattern).
				Limit(limit).
				Find(&users).Error
			if fallbackErr == nil {
				return users, nil
			}
		}
		if fbErr := r.db.WithContext(ctx).Limit(limit).Find(&users).Error; fbErr == nil {
			return users, nil
		}
		return nil, err
	}
	return users, nil
}

func (r *userRepository) GetByID(ctx context.Context, id uint) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}
