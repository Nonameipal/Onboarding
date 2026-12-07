package app

import (
	"context"

	auth "github.com/Nonameipal/AO"

	"Onboarding/internal/configs"
	deliveryHttp "Onboarding/internal/delivery/http"
	"Onboarding/internal/infrastructure/activeone"
	"Onboarding/internal/infrastructure/database"
	"Onboarding/internal/infrastructure/storage"
	"Onboarding/internal/logger"
	"Onboarding/internal/repository"
	"Onboarding/internal/service"

	"github.com/gin-gonic/gin"
)

func Run() error {
	if err := configs.Load(); err != nil {
		return err
	}
	log := logger.GetLogger()
	log.Info().Msg("starting application")
	gin.SetMode(configs.AppSettings.AppParams.GinMode)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	authMiddleware, err := auth.NewFromEnv(ctx)
	if err != nil {
		return err
	}

	db, err := database.InitConnection(ctx)
	if err != nil {
		return err
	}
	defer database.CloseConnection(db)

	activeOne := activeone.NewClient(
		configs.AppSettings.ActiveOneParams.BaseURL,
		configs.AppSettings.ActiveOneParams.ServiceKey,
	)

	mentorRepo := repository.NewMentorRepository(db)
	employeeRepo := repository.NewEmployeeRepository(db)
	onboardingRepo := repository.NewOnboardingRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	assessmentRepo := repository.NewMentorAssessmentRepository(db)

	uploads := configs.AppSettings.UploadParams
	fileStorage, err := storage.NewLocal(uploads.Dir, uploads.MaxFileSizeMB, uploads.MaxVideoSizeMB)
	if err != nil {
		return err
	}

	onboardingService := service.NewOnboardingService(
		activeOne,
		mentorRepo,
		employeeRepo,
		onboardingRepo,
		taskRepo,
		assessmentRepo,
		fileStorage,
	)
	accessService := service.NewAccessService(
		mentorRepo,
		employeeRepo,
		onboardingRepo,
		taskRepo,
		activeOne,
	)

	handler := deliveryHttp.NewHandler(db, authMiddleware, accessService, onboardingService, uploads.Dir, fileStorage.MaxRequestSize())
	router := handler.InitRoutes()

	log.Info().Msgf("server is running on port %s", configs.AppSettings.AppParams.PortRun)
	return router.Run(":" + configs.AppSettings.AppParams.PortRun)
}
