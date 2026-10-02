package main

import (
	"Onboarding/internal/app"
	"Onboarding/internal/logger"
)

// @title Onboarding API
// @version 1.0
// @description API сервиса для системы адаптации и онбординга новых сотрудников.
// @host localhost:8082
// @BasePath /

func main() {
	log := logger.GetLogger()

	if err := app.Run(); err != nil {
		log.Error().Err(err).Msg("application stopped")
	}
}
