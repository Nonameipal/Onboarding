package http

import (
	"net/http"
	"time"

	"Onboarding/internal/service/ports"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db                *gorm.DB
	onboardingService ports.OnboardingService
}

func NewHandler(db *gorm.DB, onboardingService ports.OnboardingService) *Handler {
	return &Handler{
		db:                db,
		onboardingService: onboardingService,
	}
}

// @Summary Проверка доступности сервиса (Ping)
// @Description Возвращает pong для проверки жизнеспособности сервера
// @Tags System
// @Produce json
// @Success 200 {object} map[string]string
// @Router /ping [get]
func (h *Handler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}

// @Summary Проверка здоровья сервиса и БД
// @Description Возвращает статус сервиса и статус подключения к PostgreSQL
// @Tags System
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func (h *Handler) Health(c *gin.Context) {
	dbStatus := "дисконект"
	if h.db != nil {
		sqlDB, err := h.db.DB()
		if err == nil && sqlDB.Ping() == nil {
			dbStatus = "конектед"
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"database":  dbStatus,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
