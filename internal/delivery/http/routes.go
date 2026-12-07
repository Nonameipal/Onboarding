package http

import (
	_ "Onboarding/docs"
	"Onboarding/internal/domain"
	"Onboarding/internal/infrastructure/storage"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

const (
	admin    = domain.RoleAdmin
	mentor   = domain.RoleMentor
	newcomer = domain.RoleNewcomer
)

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.Default()
	router.Use(CorsMiddleware())

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.GET("/ping", h.Ping)
	router.GET("/health", h.Health)
	router.Static("/static", "./web")
	router.StaticFile("/", "./web/index.html")
	router.StaticFile("/onboarding", "./web/index.html")
	router.Static(storage.URLPrefix, h.uploadDir)
	api := router.Group("/api/v1")
	api.Use(h.RequireAuth())

	api.GET("/me", h.Me)

	adm := api.Group("", h.RequireAdmin())
	{
		adm.GET("/users", h.SearchUsers)

		adm.GET("/mentors", h.GetMentors)
		adm.POST("/mentors", h.CreateMentor)
		adm.GET("/mentors/:id", h.GetMentorByID)
		adm.PUT("/mentors/:id", h.UpdateMentor)
		adm.DELETE("/mentors/:id", h.DeleteMentor)
		adm.POST("/mentors/:id/restore", h.RestoreMentor)

		adm.GET("/employees", h.GetEmployees)
		adm.POST("/employees", h.CreateEmployee)
		adm.GET("/employees/:id", h.GetEmployeeByID)
		adm.PUT("/employees/:id", h.UpdateEmployee)
		adm.DELETE("/employees/:id", h.DeleteEmployee)
		adm.POST("/employees/:id/restore", h.RestoreEmployee)

		adm.POST("/onboardings/start", h.StartOnboarding)

		adm.GET("/welcome/materials", h.ListWelcomeContents)
		adm.POST("/welcome/materials", h.CreateWelcomeContent)
		adm.PUT("/welcome/materials/:id", h.UpdateWelcomeContent)
		adm.DELETE("/welcome/materials/:id", h.DeleteWelcomeContent)

		adm.GET("/trainings", h.ListTrainingTemplates)
		adm.POST("/trainings", h.CreateTrainingTemplate)
		adm.PUT("/trainings/:id", h.UpdateTrainingTemplate)
		adm.DELETE("/trainings/:id", h.DeleteTrainingTemplate)

		adm.GET("/final-test/questions", h.ListQuestions)
		adm.POST("/final-test/questions", h.CreateQuestion)
		adm.PUT("/final-test/questions/:id", h.UpdateQuestion)
		adm.DELETE("/final-test/questions/:id", h.DeleteQuestion)
	}
	api.GET("/onboardings/cards", h.RequireAnyRole(admin, mentor), h.GetOnboardingCards)
	all := h.RequireOnboardingAccess("id", admin, mentor, newcomer)
	adminOrMentor := h.RequireOnboardingAccess("id", admin, mentor)
	adminOrNewcomer := h.RequireOnboardingAccess("id", admin, newcomer)
	adminOnly := h.RequireOnboardingAccess("id", admin)

	api.GET("/onboardings/:id", all, h.GetOnboardingDetails)
	api.PATCH("/onboardings/:id", adminOnly, h.UpdateOnboarding)
	api.DELETE("/onboardings/:id", adminOnly, h.DeleteOnboarding)

	api.GET("/onboardings/:id/tasks", all, h.GetTasks)
	api.GET("/onboardings/:id/tasks/progress", all, h.GetTaskProgress)
	api.POST("/onboardings/:id/tasks", adminOrMentor, h.CreateTask)

	api.GET("/onboardings/:id/manager-assessment", all, h.GetManagerAssessment)
	api.POST("/onboardings/:id/manager-assessment", adminOrMentor, h.CreateManagerAssessment)

	api.GET("/onboardings/:id/welcome", all, h.GetWelcomeSection)
	api.PATCH("/onboardings/:id/welcome/:content_id/toggle", adminOrNewcomer, h.ToggleWelcomeProgress)

	api.GET("/onboardings/:id/trainings", all, h.GetTrainingSection)
	api.PATCH("/onboardings/:id/trainings/:template_id/toggle", adminOrNewcomer, h.ToggleTrainingProgress)

	api.GET("/onboardings/:id/final-test", adminOrNewcomer, h.GetFinalTest)
	api.POST("/onboardings/:id/final-test/submit", adminOrNewcomer, h.SubmitFinalTest)
	api.POST("/onboardings/:id/final-test/reset", adminOnly, h.ResetFinalTest)
	api.GET("/tasks/:id", h.RequireTaskAccess("id", admin, mentor, newcomer), h.GetTaskByID)
	api.PUT("/tasks/:id", h.RequireTaskAccess("id", admin, mentor), h.UpdateTask)
	api.DELETE("/tasks/:id", h.RequireTaskAccess("id", admin, mentor), h.DeleteTask)

	return router
}
