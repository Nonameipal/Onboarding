package repository

import (
	"Onboarding/internal/domain"

	"gorm.io/gorm"
)

// byListStatus — фильтр мягко удалённых записей для ?status= (active по умолчанию, deleted, all).
func byListStatus(status string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		switch status {
		case domain.ListStatusDeleted:
			return db.Where("deleted_at IS NOT NULL")
		case domain.ListStatusAll:
			return db
		default:
			return db.Where("deleted_at IS NULL")
		}
	}
}
