package http

import (
	"net/http"

	_ "Onboarding/internal/delivery/dto"

	"github.com/gin-gonic/gin"
)

// @Summary Живой поиск пользователей по логину (autocomplete как в Google)
// @Description Поиск пользователей по логину: при вводе символов логина возвращает список подходящих пользователей для выпадающего списка, чтобы выбрать нужного и получить его user_id для создания наставника
// @Tags Users
// @Produce json
// @Param login query string false "Логин или подстрока логина для поиска (как в Google)"
// @Param search query string false "Поисковый запрос (альтернативный параметр)"
// @Success 200 {array} dto.UserResponse "Список найденных пользователей для выбора"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/users [get]
func (h *Handler) SearchUsers(c *gin.Context) {
	query := c.Query("login")
	if query == "" {
		query = c.Query("search")
	}
	if query == "" {
		query = c.Query("q")
	}

	users, err := h.onboardingService.SearchUsers(c.Request.Context(), query)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, users)
}
