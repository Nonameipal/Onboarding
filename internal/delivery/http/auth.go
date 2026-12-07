package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary Мой профиль
// @Description Текущий сотрудник из токена ActiveOne и его роли в Онбординге (admin, mentor, newcomer). admin — super_admin или роль onboarding: hr в auth-service. Токен получается в ActiveOne: POST /auth/login.
// @Tags Auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.MeResponse
// @Failure 401 {object} map[string]string "Нет токена или токен недействителен"
// @Router /api/v1/me [get]
func (h *Handler) Me(c *gin.Context) {
	me, err := h.accessService.Me(c.Request.Context(), currentActor(c))
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, me)
}
