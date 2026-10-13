package app

import (
	"context"

	"Onboarding/internal/configs"
	deliveryHttp "Onboarding/internal/delivery/http"
	"Onboarding/internal/infrastructure/database"
	"Onboarding/internal/logger"
	"Onboarding/internal/repository"
	"Onboarding/internal/service"
)

func Run() error {
	if err := configs.Load(); err != nil {
		return err
	}
	log := logger.GetLogger()
	log.Info().Msg("стартинг апликатион")
	db, err := database.InitConnection(context.Background())
	if err != nil {
		return err
	}
	defer database.CloseConnection(db)

	mentorRepo := repository.NewMentorRepository(db)
	employeeRepo := repository.NewEmployeeRepository(db)
	onboardingRepo := repository.NewOnboardingRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	assessmentRepo := repository.NewMentorAssessmentRepository(db)

	onboardingService := service.NewOnboardingService(
		mentorRepo,
		employeeRepo,
		onboardingRepo,
		taskRepo,
		assessmentRepo,
	)
	if err := onboardingService.SeedInitialData(context.Background()); err != nil {
		log.Warn().Err(err).Msg("failed to seed initial onboarding data")
	}


	handler := deliveryHttp.NewHandler(db, onboardingService)
	router := handler.InitRoutes()

	log.Info().Msgf("server is running on port %s", configs.AppSettings.AppParams.PortRun)
	return router.Run(":" + configs.AppSettings.AppParams.PortRun)
}
