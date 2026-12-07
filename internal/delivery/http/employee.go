package http

import (
	"net/http"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

// @Summary Получить список новичков
// @Description Возвращает список всех новичков
// @Tags Employees
// @Produce json
// @Success 200 {array} dto.EmployeeResponse "Список новичков"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Param status query string false "active (по умолчанию), deleted — удалённые, all — все"
// @Router /api/v1/employees [get]
func (h *Handler) GetEmployees(c *gin.Context) {
	employees, err := h.onboardingService.GetEmployees(c.Request.Context(), c.Query("status"))
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, employees)
}

// @Summary Получить данные новичка
// @Description Возвращает данные новичка по ID
// @Tags Employees
// @Produce json
// @Param id path int true "ID новичка"
// @Success 200 {object} dto.EmployeeResponse "Данные новичка"
// @Failure 400 {object} map[string]string "Некорректный ID"
// @Failure 404 {object} map[string]string "Новичок не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Router /api/v1/employees/{id} [get]
func (h *Handler) GetEmployeeByID(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	emp, err := h.onboardingService.GetEmployeeByID(c.Request.Context(), id)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, emp)
}

// @Summary Добавить новичка
// @Description Добавляет сотрудника ActiveOne (ao_employee_id из GET /api/v1/users) как новичка и привязывает наставника. ФИО, email и телефон берутся из ActiveOne, в auth-service выдаётся роль onboarding: basic.
// @Tags Employees
// @Accept json
// @Produce json
// @Param body body dto.CreateEmployeeRequest true "ID сотрудника ActiveOne и ID наставника"
// @Success 201 {object} dto.EmployeeResponse "Новичок успешно сохранен"
// @Failure 400 {object} map[string]string "Некорректные входные данные"
// @Failure 404 {object} map[string]string "Указанный наставник не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Router /api/v1/employees [post]
func (h *Handler) CreateEmployee(c *gin.Context) {
	var req dto.CreateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.CreateEmployee(c.Request.Context(), req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// @Summary Редактировать данные новичка
// @Description Обновляет данные новичка по ID
// @Tags Employees
// @Accept json
// @Produce json
// @Param id path int true "ID новичка"
// @Param body body dto.UpdateEmployeeRequest true "Поля для обновления"
// @Success 200 {object} dto.EmployeeResponse "Новичок успешно обновлен"
// @Failure 400 {object} map[string]string "Некорректные входные данные"
// @Failure 404 {object} map[string]string "Новичок или ментор не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Router /api/v1/employees/{id} [put]
func (h *Handler) UpdateEmployee(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	var req dto.UpdateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.UpdateEmployee(c.Request.Context(), id, req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Удалить новичка
// @Description Удаляет запись сотрудника по ID
// @Tags Employees
// @Produce json
// @Param id path int true "ID новичка"
// @Success 204 "Новичок удален"
// @Failure 400 {object} map[string]string "Некорректный ID"
// @Failure 404 {object} map[string]string "Новичок не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Router /api/v1/employees/{id} [delete]
func (h *Handler) DeleteEmployee(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}
	if err := h.onboardingService.DeleteEmployee(c.Request.Context(), id); err != nil {
		RespondWithError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}


// @Summary Восстановить новичка
// @Tags Employees
// @Security BearerAuth
// @Router /api/v1/employees/{id}/restore [post]
func (h *Handler) RestoreEmployee(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil { RespondWithError(c, errs.ErrInvalidInput); return }
	if err := h.onboardingService.RestoreEmployee(c.Request.Context(), id); err != nil {
		RespondWithError(c, err); return
	}
	c.Status(http.StatusOK)
}