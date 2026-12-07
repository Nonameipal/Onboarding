package service

import (
	"context"
	"strings"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

// fileFields — поля файла материала (одинаковые у Welcome и тренингов).
type fileFields struct {
	name, format, path *string
}

// checkAttachment проверяет загружаемый файл до сохранения записи.
func (s *onboardingService) checkAttachment(a domain.Attachment) error {
	if a.File == nil {
		return nil
	}
	_, err := s.storage.Check(*a.File)
	return err
}

// applyAttachment меняет файл материала: новый файл, внешняя ссылка или удаление.
func (s *onboardingService) applyAttachment(ctx context.Context, a domain.Attachment, f fileFields) error {
	switch {
	case a.File != nil:
		stored, err := s.storage.Save(ctx, *a.File)
		if err != nil {
			return err
		}
		*f.name, *f.format, *f.path = stored.Name, stored.Format, stored.Path
	case a.Link != nil && strings.TrimSpace(*a.Link) != "":
		link := strings.TrimSpace(*a.Link)
		if !strings.HasPrefix(link, "http://") && !strings.HasPrefix(link, "https://") {
			return errs.ErrInvalidInput
		}
		*f.name, *f.format, *f.path = "", domain.FileFormatLink, link
	case a.Remove || a.Link != nil:
		*f.name, *f.format, *f.path = "", "", ""
	}
	return nil
}

// requiredText — обязательное поле: при создании должно быть, при правке (если передано) не пустое.
func requiredText(value *string, creating bool) (string, bool, error) {
	if value == nil {
		if creating {
			return "", false, errs.ErrInvalidInput
		}
		return "", false, nil
	}
	v := strings.TrimSpace(*value)
	if v == "" {
		return "", false, errs.ErrInvalidInput
	}
	return v, true, nil
}

func checkListStatus(status string) (string, error) {
	switch status {
	case "", domain.ListStatusActive:
		return domain.ListStatusActive, nil
	case domain.ListStatusDeleted, domain.ListStatusAll:
		return status, nil
	}
	return "", errs.ErrInvalidInput
}
