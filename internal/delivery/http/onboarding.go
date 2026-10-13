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

// @Summary Получить информацию и материалы блока Welcome
// @Description Возвращает список тем welcome, статус прохождения и процент выполнения (Progress Chart)
// @Tags Welcome
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Success 200 {object} dto.WelcomeSectionResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/onboardings/{id}/welcome [get]
func (h *Handler) GetWelcomeSection(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	section, err := h.onboardingService.GetWelcomeSection(c.Request.Context(), uint(id))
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
// @Router /api/v1/onboardings/{id}/welcome/{content_id}/toggle [patch]
func (h *Handler) ToggleWelcomeProgress(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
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

	res, err := h.onboardingService.ToggleWelcomeProgress(c.Request.Context(), uint(id), uint(contentID))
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

// @Summary Получить обучающие материалы карточки Тренинги
// @Description Возвращает список материалов, чекбоксы прохождения и процент выполнения
// @Tags Trainings
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Success 200 {object} dto.TrainingSectionResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/v1/onboardings/{id}/trainings [get]
func (h *Handler) GetTrainingSection(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	section, err := h.onboardingService.GetTrainingSection(c.Request.Context(), uint(id))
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
// @Router /api/v1/onboardings/{id}/trainings/{template_id}/toggle [patch]
func (h *Handler) ToggleTrainingProgress(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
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

	res, err := h.onboardingService.ToggleTrainingProgress(c.Request.Context(), uint(id), uint(templateID))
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
// @Router /api/v1/onboardings/{id}/trainings [post]
func (h *Handler) AddTrainingMaterial(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	var req dto.CreateTrainingMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	res, err := h.onboardingService.AddTrainingMaterial(c.Request.Context(), uint(id), req)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

