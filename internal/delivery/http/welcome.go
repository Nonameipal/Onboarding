package http

import (
	"net/http"
	"strconv"

	_ "Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

// @Summary Получить информацию и материалы блока Welcome
// @Description Возвращает список тем welcome, статус прохождения и процент выполнения (Progress Chart)
// @Tags Welcome
// @Produce json
// @Param id path int true "ID процесса онбординга"
// @Success 200 {object} dto.WelcomeSectionResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/welcome [get]
func (h *Handler) GetWelcomeSection(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	section, err := h.onboardingService.GetWelcomeSection(c.Request.Context(), id)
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
// @Security BearerAuth
// @Router /api/v1/onboardings/{id}/welcome/{content_id}/toggle [patch]
func (h *Handler) ToggleWelcomeProgress(c *gin.Context) {
	id, err := parseIDParam(c, "id")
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

	res, err := h.onboardingService.ToggleWelcomeProgress(c.Request.Context(), id, uint(contentID))
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

// @Summary Добавить тему в блок Welcome
// @Description Форма multipart/form-data: поля и файл одним запросом. Тема появится у всех новичков.
// @Tags Welcome
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param topic formData string true "Тема"
// @Param content formData string false "Текст"
// @Param file formData file false "Файл: pdf, doc(x), xls(x), ppt(x), txt, картинки — до 50 МБ; mp4, webm, mov — до 250 МБ"
// @Param link formData string false "Внешняя ссылка вместо файла (http/https); пустая — убрать файл"
// @Success 201 {object} dto.WelcomeContentResponse
// @Failure 400 {object} map[string]string
// @Failure 413 {object} map[string]string "Файл больше лимита"
// @Router /api/v1/welcome/materials [post]
func (h *Handler) CreateWelcomeContent(c *gin.Context) {
	form, cleanup, err := h.parseMaterialForm(c)
	defer cleanup()
	if err != nil {
		RespondWithError(c, err)
		return
	}
	input, err := welcomeInput(form)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	res, err := h.onboardingService.CreateWelcomeContent(c.Request.Context(), input)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

// @Summary Изменить тему Welcome
// @Description Частичная правка multipart/form-data: передавайте только то, что меняете. Пустой content очищает текст. file заменяет файл, link ставит ссылку, remove_file=true убирает файл.
// @Tags Welcome
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID темы Welcome"
// @Param topic formData string false "Тема (не менять — не передавать)"
// @Param content formData string false "Текст (не менять — не передавать)"
// @Param file formData file false "Файл: pdf, doc(x), xls(x), ppt(x), txt, картинки — до 50 МБ; mp4, webm, mov — до 250 МБ"
// @Param link formData string false "Внешняя ссылка вместо файла (http/https); пустая — убрать файл"
// @Param remove_file formData bool false "Убрать файл"
// @Success 200 {object} dto.WelcomeContentResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 413 {object} map[string]string "Файл больше лимита"
// @Router /api/v1/welcome/materials/{id} [put]
func (h *Handler) UpdateWelcomeContent(c *gin.Context) {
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
	input, err := welcomeInput(form)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	res, err := h.onboardingService.UpdateWelcomeContent(c.Request.Context(), id, input)
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}

func welcomeInput(form *materialForm) (domain.WelcomeContentInput, error) {
	attachment, err := form.attachment()
	if err != nil {
		return domain.WelcomeContentInput{}, err
	}
	return domain.WelcomeContentInput{
		Topic:      form.text("topic"),
		Content:    form.text("content"),
		Attachment: attachment,
	}, nil
}

// @Summary Удалить материал Welcome (мягкое удаление)
// @Description Помечает материал блока Welcome как удалённый (deleted_at)
// @Tags Welcome
// @Produce json
// @Param id path int true "ID материала Welcome"
// @Success 204 "Материал удалён"
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/welcome/materials/{id} [delete]
func (h *Handler) DeleteWelcomeContent(c *gin.Context) {
	id, err := parseIDParam(c, "id")
	if err != nil {
		RespondWithError(c, errs.ErrInvalidInput)
		return
	}

	if err := h.onboardingService.DeleteWelcomeContent(c.Request.Context(), id); err != nil {
		RespondWithError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// @Summary Получить список всех материалов Welcome
// @Description Возвращает все активные (не удалённые) материалы блока Welcome для HR/админки
// @Tags Welcome
// @Produce json
// @Success 200 {array} dto.WelcomeContentResponse
// @Failure 500 {object} map[string]string
// @Security BearerAuth
// @Router /api/v1/welcome/materials [get]
func (h *Handler) ListWelcomeContents(c *gin.Context) {
	res, err := h.onboardingService.ListWelcomeContents(c.Request.Context())
	if err != nil {
		RespondWithError(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
