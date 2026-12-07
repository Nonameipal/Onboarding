package http

import (
	"net/http"

	_ "Onboarding/internal/delivery/dto"

	"github.com/gin-gonic/gin"
)

// @Summary Поиск сотрудников ActiveOne (autocomplete)
// @Description Ищет активных сотрудников ActiveOne по имени, фамилии или логину. Поле id из ответа передаётся как ao_employee_id при создании наставника или новичка. Доступно: HR (роль onboarding: hr в auth-service).
// @Tags Users
// @Produce json
// @Security BearerAuth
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
