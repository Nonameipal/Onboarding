package http

import (
	_ "Onboarding/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.Default()

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.GET("/ping", h.Ping)
	router.GET("/health", h.Health)

	api := router.Group("/api/v1")
	{
		api.GET("/mentors", h.GetMentors)
		api.POST("/employees", h.CreateEmployee)
		api.POST("/onboardings/start", h.StartOnboarding)
		api.GET("/onboardings/cards", h.GetOnboardingCards)
		api.POST("/onboardings/:id/tasks", h.CreateTask)
		api.GET("/onboardings/:id/tasks", h.GetTasks)
		api.GET("/onboardings/:id/tasks/progress", h.GetTaskProgress)
		api.PUT("/tasks/:id", h.UpdateTask)
		api.DELETE("/tasks/:id", h.DeleteTask)
		api.POST("/onboardings/:id/manager-assessment", h.CreateManagerAssessment)
		api.GET("/onboardings/:id/manager-assessment", h.GetManagerAssessment)
		api.GET("/onboardings/:id", h.GetOnboardingDetails)
	}

	return router
}
