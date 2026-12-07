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
	verifier          TokenVerifier
	accessService     ports.AccessService
	onboardingService ports.OnboardingService
	uploadDir         string
	maxUploadSize     int64
}

func NewHandler(db *gorm.DB, verifier TokenVerifier, accessService ports.AccessService, onboardingService ports.OnboardingService, uploadDir string, maxUploadSize int64) *Handler {
	return &Handler{
		db:                db,
		verifier:          verifier,
		accessService:     accessService,
		onboardingService: onboardingService,
		uploadDir:         uploadDir,
		maxUploadSize:     maxUploadSize,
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
	dbStatus := "disconnected"
	if h.db != nil {
		sqlDB, err := h.db.DB()
		if err == nil && sqlDB.Ping() == nil {
			dbStatus = "connected"
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"database":  dbStatus,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
