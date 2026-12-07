package http

import (
	"net/http"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

// @Summary Оценка руководителя
// @Description Создаёт оценку руководителя: автоматически подтягивает ментора, принимает комментарий и одно из трёх решений. При «Требуется дополнительное время» обязателен new_date (не дальше 3 месяцев)
// @Tags Manager Assessment
// @Accept json
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Param body body dto.CreateManagerAssessmentRequest true "Комментарий, решение и опционально new_date"
// @Success 201 {object} dto.ManagerAssessmentResponse "Оценка сохранена"
// @Failure 400 {object} map[string]string "Некорректные данные / неверное решение / дата слишком далеко"
// @Failure 404 {object} map[string]string "Онбординг не найден"
// @Failure 422 {object} map[string]string "У онбординга нет назначенного ментора"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/manager-assessment [post]
func (h *Handler) CreateManagerAssessment(c *gin.Context) {
	onboardingID, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	var req dto.CreateManagerAssessmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.CreateManagerAssessment(c.Request.Context(), onboardingID, req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// @Summary Получить оценку руководителя
// @Description Возвращает последнюю оценку руководителя по онбордингу (с автоматическим отображением ментора)
// @Tags Manager Assessment
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Success 200 {object} dto.ManagerAssessmentResponse "Оценка руководителя"
// @Failure 400 {object} map[string]string "Некорректный ID"
// @Failure 404 {object} map[string]string "Онбординг или оценка не найдены"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/manager-assessment [get]
func (h *Handler) GetManagerAssessment(c *gin.Context) {
	onboardingID, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.GetManagerAssessment(c.Request.Context(), onboardingID)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
