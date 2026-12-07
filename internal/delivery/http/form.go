package http

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

// formMemory — сколько формы держать в памяти; остальное multipart пишет во временные файлы.
const formMemory = 32 << 20

// materialForm — multipart-форма материала (Welcome или тренинг).
type materialForm struct {
	req *http.Request
}

// parseMaterialForm читает multipart-форму. Запрос ограничен максимальным размером файла,
// поэтому слишком большой файл отклоняется, не дожидаясь конца загрузки.
func (h *Handler) parseMaterialForm(c *gin.Context) (*materialForm, func(), error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxUploadSize)
	if err := c.Request.ParseMultipartForm(formMemory); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, func() {}, errs.ErrFileTooLarge
		}
		return nil, func() {}, errs.ErrInvalidInput
	}
	return &materialForm{req: c.Request}, func() { _ = c.Request.MultipartForm.RemoveAll() }, nil
}

// text — значение поля; nil, если поля нет в форме (значит «не менять»).
func (f *materialForm) text(key string) *string {
	values, ok := f.req.MultipartForm.Value[key]
	if !ok || len(values) == 0 {
		return nil
	}
	v := values[0]
	return &v
}

func (f *materialForm) boolean(key string) (*bool, error) {
	v := f.text(key)
	if v == nil || strings.TrimSpace(*v) == "" {
		return nil, nil
	}
	b, err := strconv.ParseBool(strings.TrimSpace(*v))
	if err != nil {
		return nil, fmt.Errorf("%w: %s должно быть true или false", errs.ErrInvalidInput, key)
	}
	return &b, nil
}

func (f *materialForm) integer(key string) (*int, error) {
	v := f.text(key)
	if v == nil || strings.TrimSpace(*v) == "" {
		return nil, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(*v))
	if err != nil || n < 0 {
		return nil, fmt.Errorf("%w: %s должно быть числом от 0", errs.ErrInvalidInput, key)
	}
	return &n, nil
}

// attachment — поля file, link и remove_file.
func (f *materialForm) attachment() (domain.Attachment, error) {
	remove, err := f.boolean("remove_file")
	if err != nil {
		return domain.Attachment{}, err
	}
	a := domain.Attachment{Link: f.text("link"), Remove: remove != nil && *remove}

	headers := f.req.MultipartForm.File["file"]
	switch {
	case len(headers) > 1:
		return domain.Attachment{}, fmt.Errorf("%w: не больше одного файла", errs.ErrInvalidInput)
	case len(headers) == 1:
		fh := headers[0]
		a.File = &domain.UploadFile{
			Filename: fh.Filename,
			Size:     fh.Size,
			Open:     func() (io.ReadCloser, error) { return openFile(fh) },
		}
	}
	return a, nil
}

func openFile(fh *multipart.FileHeader) (io.ReadCloser, error) {
	return fh.Open()
}
