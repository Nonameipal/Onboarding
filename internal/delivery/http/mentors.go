package http

import (
	"net/http"

	_ "Onboarding/internal/delivery/dto"

	"github.com/gin-gonic/gin"
)

// @Summary Список доступных наставников
// @Description Возвращает список всех наставников для выпадающего списка в окне «Добавить новичка»
// @Tags Mentors
// @Produce json
// @Success 200 {array} dto.MentorItemResponse "Список наставников"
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
