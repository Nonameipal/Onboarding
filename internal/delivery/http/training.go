package http

import (
	"net/http"
	"strconv"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

// @Summary Получить обучающие материалы карточки Тренинги
// @Description Возвращает список материалов, чекбоксы прохождения и процент выполнения
// @Tags Trainings
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Success 200 {object} dto.TrainingSectionResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/trainings [get]
func (h *Handler) GetTrainingSection(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	section, err := h.onboardingService.GetTrainingSection(c.Request.Context(), id)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, section)
}

// @Summary Переключить статус прохождения тренинга (чекбокс)
// @Description Меняет статус тренинга 'Пройден' / 'Не пройден' и пересчитывает общий прогресс
// @Tags Trainings
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Param template_id path int true "ID материала тренинга"
// @Success 200 {object} dto.ToggleTrainingResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/trainings/{template_id}/toggle [patch]
func (h *Handler) ToggleTrainingProgress(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	templateIDParam := c.Param("template_id")
	templateID, err := strconv.ParseUint(templateIDParam, 10, 64)
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.ToggleTrainingProgress(c.Request.Context(), id, uint(templateID))
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Добавить обучающий материал к онбордингу
// @Description Добавляет обучающий материал в произвольном формате (ссылка, видео, документ)
// @Tags Trainings
// @Accept json
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Param body body dto.CreateTrainingMaterialRequest true "Данные материала"
// @Success 201 {object} dto.TrainingProgressResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/trainings [post]
func (h *Handler) AddTrainingMaterial(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	var req dto.CreateTrainingMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.AddTrainingMaterial(c.Request.Context(), id, req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// @Summary Редактировать тренинг (шаблон)
// @Description Обновляет существующий шаблон тренинга по ID
// @Tags Trainings
// @Accept json
// @Produce json
// @Param id path int true "ID шаблона тренинга"
// @Param body body dto.UpdateTrainingMaterialRequest true "Данные для обновления"
// @Success 200 {object} dto.TrainingProgressResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/trainings/{id} [put]
func (h *Handler) UpdateTrainingTemplate(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	var req dto.UpdateTrainingMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.UpdateTrainingTemplate(c.Request.Context(), id, req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Удалить тренинг (мягкое удаление)
// @Description Помечает шаблон тренинга как удалённый (deleted_at)
// @Tags Trainings
// @Produce json
// @Param id path int true "ID шаблона тренинга"
// @Success 204 "Тренинг удалён"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/trainings/{id} [delete]
func (h *Handler) DeleteTrainingTemplate(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	if err := h.onboardingService.DeleteTrainingTemplate(c.Request.Context(), id); err != nil {
		RespondWithError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Получить список всех шаблонов тренингов
// @Description Возвращает все активные (не удалённые) шаблоны тренингов для HR/админки
// @Tags Trainings
// @Produce json
// @Success 200 {array} dto.TrainingTemplateResponse
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/trainings [get]
func (h *Handler) ListTrainingTemplates(c *gin.Context) {
	res, err := h.onboardingService.ListTrainingTemplates(c.Request.Context())
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
