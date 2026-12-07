package http

import (
	"net/http"
	"strconv"

	_ "Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

// @Summary Получить обучающие материалы карточки Тренинги
// @Description Возвращает список материалов, чекбоксы прохождения и процент выполнения
// @Tags Trainings
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Success 200 {object} dto.TrainingSectionResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/trainings [get]
func (h *Handler) GetTrainingSection(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	section, err := h.onboardingService.GetTrainingSection(c.Request.Context(), id)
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
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/trainings/{template_id}/toggle [patch]
func (h *Handler) ToggleTrainingProgress(c *gin.Context) {
	id, err := parseIDParam(c, "id")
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

	res, err := h.onboardingService.ToggleTrainingProgress(c.Request.Context(), id, uint(templateID))
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Добавить материал тренинга
// @Description Форма multipart/form-data: поля и файл одним запросом. Материал появится у всех новичков.
// @Tags Trainings
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param material_name formData string true "Название"
// @Param description formData string false "Описание"
// @Param is_required formData bool false "Обязательный"
// @Param order_number formData int false "Порядок в списке (меньше — выше)"
// @Param file formData file false "Файл: pdf, doc(x), xls(x), ppt(x), txt, картинки — до 50 МБ; mp4, webm, mov — до 250 МБ"
// @Param link formData string false "Внешняя ссылка вместо файла (http/https); пустая — убрать файл"
// @Success 201 {object} dto.TrainingTemplateResponse
// @Failure 400 {object} map[string]string
// @Failure 413 {object} map[string]string "Файл больше лимита"
// @Router /api/v1/trainings [post]
func (h *Handler) CreateTrainingTemplate(c *gin.Context) {
	form, cleanup, err := h.parseMaterialForm(c)
	defer cleanup()
	if err != nil {
		RespondWithError(c, err)
		return
	}
	input, err := trainingInput(form)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	res, err := h.onboardingService.CreateTrainingTemplate(c.Request.Context(), input)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// @Summary Изменить материал тренинга
// @Description Частичная правка multipart/form-data: передавайте только то, что меняете. Пустой description очищает описание. file заменяет файл, link ставит ссылку, remove_file=true убирает файл.
// @Tags Trainings
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID материала"
// @Param material_name formData string false "Название (не менять — не передавать)"
// @Param description formData string false "Описание (не менять — не передавать)"
// @Param is_required formData bool false "Обязательный"
// @Param order_number formData int false "Порядок в списке"
// @Param file formData file false "Файл: pdf, doc(x), xls(x), ppt(x), txt, картинки — до 50 МБ; mp4, webm, mov — до 250 МБ"
// @Param link formData string false "Внешняя ссылка вместо файла (http/https); пустая — убрать файл"
// @Param remove_file formData bool false "Убрать файл"
// @Success 200 {object} dto.TrainingTemplateResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 413 {object} map[string]string "Файл больше лимита"
// @Router /api/v1/trainings/{id} [put]
func (h *Handler) UpdateTrainingTemplate(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}
	form, cleanup, err := h.parseMaterialForm(c)
	defer cleanup()
	if err != nil {
		RespondWithError(c, err)
		return
	}
	input, err := trainingInput(form)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	res, err := h.onboardingService.UpdateTrainingTemplate(c.Request.Context(), id, input)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func trainingInput(form *materialForm) (domain.TrainingTemplateInput, error) {
	isRequired, err := form.boolean("is_required")
	if err != nil {
		return domain.TrainingTemplateInput{}, err
	}
	order, err := form.integer("order_number")
	if err != nil {
		return domain.TrainingTemplateInput{}, err
	}
	attachment, err := form.attachment()
	if err != nil {
		return domain.TrainingTemplateInput{}, err
	}
	return domain.TrainingTemplateInput{
		MaterialName: form.text("material_name"),
		Description:  form.text("description"),
		IsRequired:   isRequired,
		OrderNumber:  order,
		Attachment:   attachment,
	}, nil
}

// @Summary Удалить тренинг (мягкое удаление)
// @Description Помечает шаблон тренинга как удалённый (deleted_at)
// @Tags Trainings
// @Produce json
// @Param id path int true "ID шаблона тренинга"
// @Success 204 "Тренинг удалён"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/trainings/{id} [delete]
func (h *Handler) DeleteTrainingTemplate(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	if err := h.onboardingService.DeleteTrainingTemplate(c.Request.Context(), id); err != nil {
		RespondWithError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Получить список всех шаблонов тренингов
// @Description Возвращает все активные (не удалённые) шаблоны тренингов для HR/админки
// @Tags Trainings
// @Produce json
// @Success 200 {array} dto.TrainingTemplateResponse
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/trainings [get]
func (h *Handler) ListTrainingTemplates(c *gin.Context) {
	res, err := h.onboardingService.ListTrainingTemplates(c.Request.Context())
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
