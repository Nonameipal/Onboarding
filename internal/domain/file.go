package domain

import "io"

// FileFormatLink — материал по внешней ссылке, без загруженного файла.
const FileFormatLink = "link"

// UploadFile — файл из формы, ещё не сохранённый.
type UploadFile struct {
	Filename string
	Size     int64
	Open     func() (io.ReadCloser, error)
}

// StoredFile — сохранённый файл: исходное имя, формат по расширению и путь для ссылки (/files/...).
type StoredFile struct {
	Name   string
	Format string
	Path   string
}

// Attachment — что сделать с файлом материала. Приоритет: File, потом Link, потом Remove.
// Пустой Link тоже убирает файл.
type Attachment struct {
	File   *UploadFile
	Link   *string
	Remove bool
}

// Статусы для списков наставников и новичков (?status=).
const (
	ListStatusActive  = "active"
	ListStatusDeleted = "deleted"
	ListStatusAll     = "all"
)

// WelcomeContentInput — создание (Topic обязателен) или частичная правка темы Welcome: nil = не менять.
type WelcomeContentInput struct {
	Topic      *string
	Content    *string
	Attachment Attachment
}

// TrainingTemplateInput — создание (MaterialName обязателен) или частичная правка материала тренинга.
type TrainingTemplateInput struct {
	MaterialName *string
	Description  *string
	IsRequired   *bool
	OrderNumber  *int
	Attachment   Attachment
}
