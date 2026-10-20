package http

import (
	"net/http"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

// @Summary Получить вопросы финального тестирования новичка
// @Description Возвращает вопросы теста. Доступно только после решения руководителя 'Онбординг успешно пройден'
// @Tags Onboarding
// @Produce json
// @Param id path int true "ID онбординга"
// @Success 200 {array} dto.FinalTestQuestion "Список вопросов теста"
// @Failure 400 {object} map[string]string "Тест еще не доступен или некорректный ID"
// @Failure 404 {object} map[string]string "Онбординг не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/onboardings/{id}/final-test [get]
func (h *Handler) GetFinalTest(c *gin.Context) {
	onboardingID, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.GetFinalTest(c.Request.Context(), onboardingID)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Отправить ответы на финальный тест
// @Description Проверяет ответы новичка (проходной балл 80%). При успешной сдаче статус меняется на 'Онбординг успешно завершен'
// @Tags Onboarding
// @Accept json
// @Produce json
// @Param id path int true "ID онбординга"
// @Param body body dto.SubmitTestRequest true "Ответы на вопросы"
// @Success 200 {object} dto.TestResultResponse "Результаты тестирования со статусом новичка"
// @Failure 400 {object} map[string]string "Тест не доступен или некорректные данные"
// @Failure 404 {object} map[string]string "Онбординг не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/onboardings/{id}/final-test/submit [post]
func (h *Handler) SubmitFinalTest(c *gin.Context) {
	onboardingID, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	var req dto.SubmitTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.SubmitFinalTest(c.Request.Context(), onboardingID, req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
