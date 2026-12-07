package domain

// DirectoryEmployee — сотрудник из справочника ActiveOne (в БД Онбординга не хранится).
type DirectoryEmployee struct {
	ID         int64
	Login      string
	FullName   string
	Email      string
	Phone      string
	Position   string
	Department string
	Role       string
	IsActive   bool
}
