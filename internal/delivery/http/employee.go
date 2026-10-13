package http

import (
	"net/http"

	"Onboarding/internal/delivery/dto"

	"github.com/gin-gonic/gin"
)

// @Summary Добавить новичка
// @Description Создает запись нового сотрудника и привязывает выбранного наставника
// @Tags Employees
// @Accept json
// @Produce json
// @Param body body dto.CreateEmployeeRequest true "Данные новичка и ID ментора"
// @Success 201 {object} dto.EmployeeResponse "Новичок успешно сохранен"
// @Failure 400 {object} map[string]string "Некорректные входные данные"
// @Failure 404 {object} map[string]string "Указанный наставник не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/employees [post]
func (h *Handler) CreateEmployee(c *gin.Context) {
	var req dto.CreateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Некорректные входные данные. Нужен JSON с полями: full_name, year_of_birth, phone, mentor_id",
			"details": err.Error(),
		})
		return
	}

	res, err := h.onboardingService.CreateEmployee(c.Request.Context(), req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}
