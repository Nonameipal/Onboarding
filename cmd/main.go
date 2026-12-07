package main

import (
	"Onboarding/internal/app"
	"Onboarding/internal/logger"
)

// @title Onboarding API
// @version 1.0
// @description API сервиса для системы адаптации и онбординга новых сотрудников. HR — роль onboarding: hr в auth-service (выдаёт super_admin); наставник и новичок — записи Онбординга, роли mentor и basic Онбординг выдаёт в auth-service сам.
// @host localhost:8082
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите "Bearer <accessToken>" (токен из ActiveOne: POST /auth/login)

func main() {
	log := logger.GetLogger()

	if err := app.Run(); err != nil {
		log.Error().Err(err).Msg("application stopped")
	}
}
