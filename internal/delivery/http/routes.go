package http

import (
	_ "Onboarding/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.Default()

	// Swagger API docs
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// System health & ping
	router.GET("/ping", h.Ping)
	router.GET("/health", h.Health)

	// Static web UI
	router.Static("/static", "./web")
	router.StaticFile("/", "./web/index.html")
	router.StaticFile("/onboarding", "./web/index.html")

	api := router.Group("/api/v1")
	{
		// Users search for mentor selection
		api.GET("/users", h.SearchUsers)

		// Mentors CRUD
		api.GET("/mentors", h.GetMentors)
		api.POST("/mentors", h.CreateMentor)
		api.GET("/mentors/:id", h.GetMentorByID)
		api.PUT("/mentors/:id", h.UpdateMentor)
		api.DELETE("/mentors/:id", h.DeleteMentor)
		api.POST("/mentors/:id/restore", h.RestoreMentor)

		// Employees CRUD
		api.GET("/employees", h.GetEmployees)
		api.POST("/employees", h.CreateEmployee)
		api.GET("/employees/:id", h.GetEmployeeByID)
		api.PUT("/employees/:id", h.UpdateEmployee)
		api.DELETE("/employees/:id", h.DeleteEmployee)
		api.POST("/employees/:id/restore", h.RestoreEmployee)

		api.POST("/onboardings/start", h.StartOnboarding)
		api.GET("/onboardings/cards", h.GetOnboardingCards)
		api.POST("/onboardings/:id/tasks", h.CreateTask)
		api.GET("/onboardings/:id/tasks", h.GetTasks)
		api.GET("/onboardings/:id/tasks/progress", h.GetTaskProgress)
		api.PUT("/tasks/:id", h.UpdateTask)
		api.GET("/tasks/:id", h.GetTaskByID)
		api.DELETE("/tasks/:id", h.DeleteTask)
		api.POST("/onboardings/:id/manager-assessment", h.CreateManagerAssessment)
		api.GET("/onboardings/:id/manager-assessment", h.GetManagerAssessment)
		api.GET("/onboardings/:id", h.GetOnboardingDetails)
		api.PATCH("/onboardings/:id", h.UpdateOnboarding)
		api.DELETE("/onboardings/:id", h.DeleteOnboarding)

		api.GET("/onboardings/:id/final-test", h.GetFinalTest)
		api.POST("/onboardings/:id/final-test/submit", h.SubmitFinalTest)

		// Welcome section & interactive topics
		api.GET("/onboardings/:id/welcome", h.GetWelcomeSection)
		api.PATCH("/onboardings/:id/welcome/:content_id/toggle", h.ToggleWelcomeProgress)
		api.GET("/welcome/materials", h.ListWelcomeContents)
		api.POST("/welcome/materials", h.CreateWelcomeContent)
		api.PUT("/welcome/materials/:id", h.UpdateWelcomeContent)
		api.DELETE("/welcome/materials/:id", h.DeleteWelcomeContent)

		// Training section & interactive materials
		api.GET("/onboardings/:id/trainings", h.GetTrainingSection)
		api.PATCH("/onboardings/:id/trainings/:template_id/toggle", h.ToggleTrainingProgress)
		api.POST("/onboardings/:id/trainings", h.AddTrainingMaterial)
		api.GET("/trainings", h.ListTrainingTemplates)
		api.PUT("/trainings/:id", h.UpdateTrainingTemplate)
		api.DELETE("/trainings/:id", h.DeleteTrainingTemplate)

		// Final test reset
		api.POST("/onboardings/:id/final-test/reset", h.ResetFinalTest)

		// CRUD for final test questions
		api.POST("/final-test/questions", h.CreateQuestion)
		api.PUT("/final-test/questions/:id", h.UpdateQuestion)
		api.DELETE("/final-test/questions/:id", h.DeleteQuestion)
	}

	return router
}
