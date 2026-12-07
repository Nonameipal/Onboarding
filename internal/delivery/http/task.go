package http

import (
	"net/http"
	"strconv"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

// @Summary Создать задачу онбординга
// @Description Создаёт задачу для указанного процесса онбординга с дедлайном и куратором
// @Tags Tasks
// @Accept json
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Param body body dto.CreateTaskRequest true "Данные задачи"
// @Success 201 {object} dto.TaskResponse "Задача успешно создана"
// @Failure 400 {object} map[string]string "Некорректные входные данные"
// @Failure 404 {object} map[string]string "Онбординг или куратор не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/tasks [post]
func (h *Handler) CreateTask(c *gin.Context) {
	onboardingID, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.CreateTask(c.Request.Context(), onboardingID, req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// @Summary Список задач онбординга
// @Description Возвращает все задачи указанного процесса онбординга
// @Tags Tasks
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Success 200 {array} dto.TaskResponse "Список задач"
// @Failure 400 {object} map[string]string "Некорректный ID"
// @Failure 404 {object} map[string]string "Онбординг не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/tasks [get]
func (h *Handler) GetTasks(c *gin.Context) {
	onboardingID, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.GetTasks(c.Request.Context(), onboardingID)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Прогресс выполнения задач
// @Description Возвращает данные для диаграммы прогресса: total, completed, percent
// @Tags Tasks
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Success 200 {object} dto.TaskProgressResponse "Прогресс задач"
// @Failure 400 {object} map[string]string "Некорректный ID"
// @Failure 404 {object} map[string]string "Онбординг не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/tasks/progress [get]
func (h *Handler) GetTaskProgress(c *gin.Context) {
	onboardingID, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.GetTaskProgress(c.Request.Context(), onboardingID)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Редактировать задачу
// @Description Обновляет поля задачи (title, description, deadline, curator_id, status)
// @Tags Tasks
// @Accept json
// @Produce json
// @Param id path int true "ID задачи"
// @Param body body dto.UpdateTaskRequest true "Поля для обновления"
// @Success 200 {object} dto.TaskResponse "Задача обновлена"
// @Failure 400 {object} map[string]string "Некорректные входные данные"
// @Failure 404 {object} map[string]string "Задача или куратор не найден"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Router /api/v1/tasks/{id} [put]
func (h *Handler) UpdateTask(c *gin.Context) {
	taskID, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.UpdateTask(c.Request.Context(), taskID, req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Удалить задачу
// @Description Удаляет задачу по ID
// @Tags Tasks
// @Produce json
// @Param id path int true "ID задачи"
// @Success 204 "Задача удалена"
// @Failure 400 {object} map[string]string "Некорректный ID"
// @Failure 404 {object} map[string]string "Задача не найдена"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Security BearerAuth
// @Router /api/v1/tasks/{id} [delete]
func (h *Handler) DeleteTask(c *gin.Context) {
	taskID, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	if err := h.onboardingService.DeleteTask(c.Request.Context(), taskID); err != nil {
		RespondWithError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func parseIDParam(c *gin.Context, name string) (uint, error) {
	idParam := c.Param(name)
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(id), nil
}

// @Summary Получить задачу по ID
// @Tags Tasks
// @Produce json
// @Param id path int true "ID задачи"
// @Success 200 {object} dto.TaskResponse
// @Security BearerAuth
// @Router /api/v1/tasks/{id} [get]
func (h *Handler) GetTaskByID(c *gin.Context) {
	taskID, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}
	res, err := h.onboardingService.GetTaskByID(c.Request.Context(), taskID)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}