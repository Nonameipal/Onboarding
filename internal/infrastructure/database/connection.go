package database

import (
	"context"
	"fmt"

	"Onboarding/internal/configs"
	appLogger "Onboarding/internal/logger"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitConnection(ctx context.Context) (*gorm.DB, error) {
	connectionConfigs := configs.AppSettings.PostgresParams
	connStr := fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		connectionConfigs.User,
		connectionConfigs.Password,
		connectionConfigs.Host,
		connectionConfigs.Port,
		connectionConfigs.Database,
	)

	gormDB, err := gorm.Open(postgres.Open(connStr), &gorm.Config{})
	if err != nil {
		appLogger.GetLogger().Error().Err(err).Msg("failed to establish connection to shared postgresql database")
		return nil, err
	}

	appLogger.GetLogger().Info().Msg("shared postgresql connection established successfully")
	return gormDB, nil
}

func CloseConnection(db *gorm.DB) {
	if db != nil {
		if sqlDB, err := db.DB(); err == nil && sqlDB != nil {
			_ = sqlDB.Close()
		}
	}
}
