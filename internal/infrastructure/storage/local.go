// Package storage хранит файлы материалов на диске; отдаются они открыто по /files/...
package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

// URLPrefix — по этому пути роутер отдаёт каталог с файлами.
const URLPrefix = "/files"

var videoFormats = map[string]bool{"mp4": true, "webm": true, "mov": true}

var allowedFormats = map[string]bool{
	"pdf": true, "doc": true, "docx": true, "xls": true, "xlsx": true, "ppt": true, "pptx": true, "txt": true,
	"jpg": true, "jpeg": true, "png": true, "gif": true, "webp": true,
	"mp4": true, "webm": true, "mov": true,
}

type Local struct {
	dir          string
	maxFileSize  int64
	maxVideoSize int64
}

func NewLocal(dir string, maxFileSizeMB, maxVideoSizeMB int64) (*Local, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("upload dir %s: %w", dir, err)
	}
	return &Local{dir: dir, maxFileSize: maxFileSizeMB << 20, maxVideoSize: maxVideoSizeMB << 20}, nil
}

// MaxRequestSize — наибольший запрос с файлом (видео + поля формы).
func (s *Local) MaxRequestSize() int64 {
	return max(s.maxFileSize, s.maxVideoSize) + 1<<20
}

// Check проверяет формат и размер до сохранения.
func (s *Local) Check(file domain.UploadFile) (string, error) {
	format := strings.TrimPrefix(strings.ToLower(filepath.Ext(file.Filename)), ".")
	if !allowedFormats[format] {
		return "", fmt.Errorf("%w: .%s", errs.ErrUnsupportedFileType, format)
	}
	limit := s.maxFileSize
	if videoFormats[format] {
		limit = s.maxVideoSize
	}
	if file.Size > limit {
		return "", fmt.Errorf("%w: не больше %d МБ", errs.ErrFileTooLarge, limit>>20)
	}
	return format, nil
}

// Save сохраняет файл в <dir>/ГГГГ/ММ/ДД/<случайное имя>.<формат>.
func (s *Local) Save(ctx context.Context, file domain.UploadFile) (*domain.StoredFile, error) {
	format, err := s.Check(file)
	if err != nil {
		return nil, err
	}

	random := make([]byte, 16)
	if _, err := rand.Read(random); err != nil {
		return nil, err
	}
	rel := filepath.Join(time.Now().Format("2006/01/02"), hex.EncodeToString(random)+"."+format)
	full := filepath.Join(s.dir, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return nil, err
	}

	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()
	dst, err := os.Create(full)
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(dst, readerWithContext{ctx: ctx, r: src}); err != nil {
		_ = dst.Close()
		_ = os.Remove(full)
		return nil, err
	}
	if err := dst.Close(); err != nil {
		return nil, err
	}

	return &domain.StoredFile{
		Name:   filepath.Base(file.Filename),
		Format: format,
		Path:   URLPrefix + "/" + filepath.ToSlash(rel),
	}, nil
}

// readerWithContext прерывает копирование, если клиент отменил запрос.
type readerWithContext struct {
	ctx context.Context
	r   io.Reader
}

func (rc readerWithContext) Read(p []byte) (int, error) {
	if err := rc.ctx.Err(); err != nil {
		return 0, err
	}
	return rc.r.Read(p)
}
