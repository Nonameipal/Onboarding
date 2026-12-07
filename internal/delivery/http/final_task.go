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
// @Security BearerAuth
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
// @Security BearerAuth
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

// @Summary Сбросить финальный тест на пересдачу
// @Description Сбрасывает флаги теста и возвращает статус на пересдачу, если новичок не набрал 80%
// @Tags Onboarding
// @Produce json
// @Param id path int true "ID онбординга"
// @Success 200 {object} dto.ResetTestResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/final-test/reset [post]
func (h *Handler) ResetFinalTest(c *gin.Context) {
	onboardingID, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.ResetFinalTest(c.Request.Context(), onboardingID)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Вопросы финального теста (справочник HR)
// @Description Все вопросы с вариантами и правильными ответами (is_correct).
// @Tags FinalTest
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dto.QuestionResponse
// @Failure 403 {object} map[string]string
// @Router /api/v1/final-test/questions [get]
func (h *Handler) ListQuestions(c *gin.Context) {
	questions, err := h.onboardingService.ListQuestions(c.Request.Context())
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, questions)
}

// @Summary Создать вопрос для финального теста
// @Description Добавляет новый вопрос с вариантами ответов
// @Tags FinalTest
// @Accept json
// @Produce json
// @Param body body dto.CreateQuestionRequest true "Данные вопроса"
// @Success 201 {object} dto.QuestionResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/final-test/questions [post]
func (h *Handler) CreateQuestion(c *gin.Context) {
	var req dto.CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.CreateQuestion(c.Request.Context(), req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// @Summary Обновить вопрос финального теста
// @Description Редактирует текст вопроса и варианты ответов
// @Tags FinalTest
// @Accept json
// @Produce json
// @Param id path int true "ID вопроса"
// @Param body body dto.UpdateQuestionRequest true "Данные для обновления"
// @Success 200 {object} dto.QuestionResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/final-test/questions/{id} [put]
func (h *Handler) UpdateQuestion(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	var req dto.UpdateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.UpdateQuestion(c.Request.Context(), id, req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Удалить вопрос финального теста
// @Description Полностью удаляет вопрос и его варианты ответов
// @Tags FinalTest
// @Produce json
// @Param id path int true "ID вопроса"
// @Success 204 "Вопрос удалён"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/final-test/questions/{id} [delete]
func (h *Handler) DeleteQuestion(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	if err := h.onboardingService.DeleteQuestion(c.Request.Context(), id); err != nil {
		RespondWithError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
