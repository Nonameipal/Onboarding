package http

import (
	"net/http"
	"strconv"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

// @Summary Начать процесс онбординга
// @Description Запускает процесс адаптации новичка со статусом 'Онбординг запущен'
// @Tags Onboarding
// @Accept json
// @Produce json
// @Param body body dto.StartOnboardingRequest true "ID сотрудника"
// @Success 201 {object} dto.OnboardingResponse "Процесс онбординга успешно запущен"
// @Failure 400 {object} map[string]string "Некорректный запрос"
// @Failure 404 {object} map[string]string "Сотрудник не найден"
// @Failure 409 {object} map[string]string "Онбординг уже запущен для этого сотрудника"
// @Failure 422 {object} map[string]string "За сотрудником не закреплен наставник"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/onboardings/start [post]
func (h *Handler) StartOnboarding(c *gin.Context) {
	var req dto.StartOnboardingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Некорректные входные данные. Нужен JSON: {\"employee_id\": <число>}",
		})
		return
	}
	if req.EmployeeID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "employee_id обязателен и должен быть больше 0",
		})
		return
	}

	res, err := h.onboardingService.StartOnboarding(c.Request.Context(), req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// @Summary Карточки онбординга
// @Description Возвращает список карточек новичков со статусами и наставниками для главного окна
// @Tags Onboarding
// @Produce json
// @Success 200 {array} dto.OnboardingCardResponse "Список карточек онбординга"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/onboardings/cards [get]
func (h *Handler) GetOnboardingCards(c *gin.Context) {
	cards, err := h.onboardingService.GetOnboardingCards(c.Request.Context())
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, cards)
}

// @Summary Детальная информация по карточке онбординга
// @Description Возвращает подробные сведения: задачи, welcome-курс, тесты и отзывы наставника
// @Tags Onboarding
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Success 200 {object} dto.OnboardingDetailsResponse "Детали онбординга"
// @Failure 400 {object} map[string]string "Некорректный ID"
// @Failure 404 {object} map[string]string "Запись онбординга не найдена"
// @Failure 500 {object} map[string]string "Внутренняя ошибка сервера"
// @Router /api/v1/onboardings/{id} [get]
func (h *Handler) GetOnboardingDetails(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	details, err := h.onboardingService.GetOnboardingDetails(c.Request.Context(), uint(id))
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, details)
}