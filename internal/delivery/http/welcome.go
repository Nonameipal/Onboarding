package http

import (
	"net/http"
	"strconv"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

// @Summary Получить информацию и материалы блока Welcome
// @Description Возвращает список тем welcome, статус прохождения и процент выполнения (Progress Chart)
// @Tags Welcome
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Success 200 {object} dto.WelcomeSectionResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/welcome [get]
func (h *Handler) GetWelcomeSection(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	section, err := h.onboardingService.GetWelcomeSection(c.Request.Context(), id)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, section)
}

// @Summary Переключить статус прохождения темы Welcome (чекбокс)
// @Description Меняет статус темы 'Пройден' / 'Не пройден' и возвращает обновленный процент Welcome
// @Tags Welcome
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Param content_id path int true "ID темы Welcome"
// @Success 200 {object} dto.ToggleWelcomeResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/welcome/{content_id}/toggle [patch]
func (h *Handler) ToggleWelcomeProgress(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	contentIDParam := c.Param("content_id")
	contentID, err := strconv.ParseUint(contentIDParam, 10, 64)
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.ToggleWelcomeProgress(c.Request.Context(), id, uint(contentID))
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Добавить тему в блок Welcome
// @Description Создает новый ознакомительный материал
// @Tags Welcome
// @Accept json
// @Produce json
// @Param body body dto.CreateWelcomeContentRequest true "Данные темы"
// @Success 201 {object} dto.WelcomeProgressResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/welcome/materials [post]
func (h *Handler) CreateWelcomeContent(c *gin.Context) {
	var req dto.CreateWelcomeContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.CreateWelcomeContent(c.Request.Context(), req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// @Summary Редактировать материал Welcome
// @Description Обновляет существующий материал блока Welcome по ID
// @Tags Welcome
// @Accept json
// @Produce json
// @Param id path int true "ID материала Welcome"
// @Param body body dto.UpdateWelcomeContentRequest true "Данные для обновления"
// @Success 200 {object} dto.WelcomeProgressResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/welcome/materials/{id} [put]
func (h *Handler) UpdateWelcomeContent(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	var req dto.UpdateWelcomeContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.UpdateWelcomeContent(c.Request.Context(), id, req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Удалить материал Welcome (мягкое удаление)
// @Description Помечает материал блока Welcome как удалённый (deleted_at)
// @Tags Welcome
// @Produce json
// @Param id path int true "ID материала Welcome"
// @Success 204 "Материал удалён"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/welcome/materials/{id} [delete]
func (h *Handler) DeleteWelcomeContent(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	if err := h.onboardingService.DeleteWelcomeContent(c.Request.Context(), id); err != nil {
		RespondWithError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Получить список всех материалов Welcome
// @Description Возвращает все активные (не удалённые) материалы блока Welcome для HR/админки
// @Tags Welcome
// @Produce json
// @Success 200 {array} dto.WelcomeContentResponse
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/welcome/materials [get]
func (h *Handler) ListWelcomeContents(c *gin.Context) {
	res, err := h.onboardingService.ListWelcomeContents(c.Request.Context())
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
