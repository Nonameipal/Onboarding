package database

import (
	"context"
	"fmt"
	"time"

	"Onboarding/internal/configs"
	"Onboarding/internal/domain"
	appLogger "Onboarding/internal/logger"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitConnection(ctx context.Context) (*gorm.DB, error) {
	log := appLogger.GetLogger()
	params := configs.AppSettings.PostgresParams
	connStr := fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=%s",
		params.User,
		params.Password,
		params.Host,
		params.Port,
		params.Database,
		params.SSLMode,
	)

	var db *gorm.DB
	var err error
	for i := 0; i < 15; i++ {
		db, err = gorm.Open(postgres.Open(connStr), &gorm.Config{})
		if err == nil {
			sqlDB, errDB := db.DB()
			if errDB == nil {
				if err = sqlDB.PingContext(ctx); err == nil {
					break
				}
			} else {
				err = errDB
			}
		}
		log.Warn().Err(err).Msg("waiting for database to be ready...")
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Info().Msg("postgresql connection established, running AutoMigrate...")
	if err := Migrate(db); err != nil {
		log.Error().Err(err).Msg("failed to run AutoMigrate")
		return nil, err
	}
	log.Info().Msg("AutoMigrate completed successfully")

	return db, nil
}

// Migrate создаёт и обновляет таблицы Онбординга. Порядок важен: сначала таблицы,
// на которые ссылаются внешние ключи.
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.Mentor{},
		&domain.Employee{},
		&domain.Onboarding{},
		&domain.Task{},
		&domain.MentorAssessment{},
		&domain.WelcomeContent{},
		&domain.WelcomeProgress{},
		&domain.TrainingTemplate{},
		&domain.TrainingProgress{},
		&domain.Question{},
		&domain.Option{},
	)
}

func CloseConnection(db *gorm.DB) {
	if db != nil {
		if sqlDB, err := db.DB(); err == nil && sqlDB != nil {
			_ = sqlDB.Close()
		}
	}
}
