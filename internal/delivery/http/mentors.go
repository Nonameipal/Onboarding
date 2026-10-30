package http

import (
	"net/http"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

// @Summary Список доступных наставников
// @Description Возвращает список всех наставников
// @Tags Mentors
// @Produce json
// @Success 200 {array} dto.MentorResponse "Список наставников"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/mentors [get]
func (h *Handler) GetMentors(c *gin.Context) {
	mentors, err := h.onboardingService.GetMentors(c.Request.Context())
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, mentors)
}

// @Summary Получить данные наставника
// @Description Возвращает данные наставника по ID
// @Tags Mentors
// @Produce json
// @Param id path int true "ID наставника"
// @Success 200 {object} dto.MentorResponse "Данные наставника"
// @Failure 400 {object} map[string]string "Некорректный ID"
// @Failure 404 {object} map[string]string "Наставник не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/mentors/{id} [get]
func (h *Handler) GetMentorByID(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	mentor, err := h.onboardingService.GetMentorByID(c.Request.Context(), id)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, mentor)
}

// @Summary Создать наставника
// @Description Назначает существующего пользователя системы наставником по его ID из таблицы users
// @Tags Mentors
// @Accept json
// @Produce json
// @Param body body dto.CreateMentorRequest true "ID пользователя {user_id: 1}"
// @Success 201 {object} dto.MentorResponse "Наставник назначен"
// @Failure 400 {object} map[string]string "Некорректные входные данные"
// @Failure 404 {object} map[string]string "Пользователь не найден"
// @Failure 409 {object} map[string]string "Пользователь уже является наставником"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/mentors [post]
func (h *Handler) CreateMentor(c *gin.Context) {
	var req dto.CreateMentorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.CreateMentor(c.Request.Context(), req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// @Summary Редактировать данные наставника
// @Description Обновляет данные наставника по ID
// @Tags Mentors
// @Accept json
// @Produce json
// @Param id path int true "ID наставника"
// @Param body body dto.UpdateMentorRequest true "Поля для обновления"
// @Success 200 {object} dto.MentorResponse "Наставник обновлен"
// @Failure 400 {object} map[string]string "Некорректные входные данные"
// @Failure 404 {object} map[string]string "Наставник не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/mentors/{id} [put]
func (h *Handler) UpdateMentor(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	var req dto.UpdateMentorRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.UpdateMentor(c.Request.Context(), id, req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Удалить наставника
// @Description Мягко удаляет наставника по ID
// @Tags Mentors
// @Produce json
// @Param id path int true "ID наставника"
// @Success 204 "Наставник удален"
// @Failure 400 {object} map[string]string "Некорректный ID"
// @Failure 404 {object} map[string]string "Наставник не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/mentors/{id} [delete]
func (h *Handler) DeleteMentor(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	if err := h.onboardingService.DeleteMentor(c.Request.Context(), id); err != nil {
		RespondWithError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}


// @Summary Восстановить наставника
// @Tags Mentors
// @Router /api/v1/mentors/{id}/restore [post]
func (h *Handler) RestoreMentor(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil { RespondWithError(c, errs.ErrInvalidInput); return }
	if err := h.onboardingService.RestoreMentor(c.Request.Context(), id); err != nil {
		RespondWithError(c, err); return
	}
	c.Status(http.StatusOK)
}