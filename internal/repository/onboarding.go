package repository

import (
	"context"
	"errors"
	"time"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
	"Onboarding/internal/service/ports"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type onboardingRepository struct {
	db *gorm.DB
}

func NewOnboardingRepository(db *gorm.DB) ports.OnboardingRepository {
	return &onboardingRepository{db: db}
}

func (r *onboardingRepository) Create(ctx context.Context, onboarding *domain.Onboarding) error {
	return r.db.WithContext(ctx).Create(onboarding).Error
}

func (r *onboardingRepository) GetByID(ctx context.Context, id uint) (*domain.Onboarding, error) {
	var onboarding domain.Onboarding
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("Mentor").
		Where("id = ? AND deleted_at IS NULL", id).
		First(&onboarding).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrOnboardingNotFound
		}
		return nil, err
	}
	return &onboarding, nil
}

func (r *onboardingRepository) GetByEmployeeID(ctx context.Context, employeeID uint) (*domain.Onboarding, error) {
	var onboarding domain.Onboarding
	err := r.db.WithContext(ctx).
		Where("employee_id = ? AND deleted_at IS NULL", employeeID).
		First(&onboarding).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &onboarding, nil
}

func (r *onboardingRepository) Update(ctx context.Context, onboarding *domain.Onboarding) error {
	if onboarding == nil || onboarding.ID == 0 {
		return errs.ErrInvalidInput
	}
	// Обновляем только поля онбординга, без каскада по ассоциациям
	return r.db.WithContext(ctx).Model(onboarding).Updates(map[string]interface{}{
		"status":            onboarding.Status,
		"planned_end_date":  onboarding.PlannedEndDate,
		"actual_end_date":   onboarding.ActualEndDate,
		"extended_deadline": onboarding.ExtendedDeadline,
		"updated_at":        onboarding.UpdatedAt,
	}).Error
}

func (r *onboardingRepository) ListCards(ctx context.Context) ([]domain.Onboarding, error) {
	var onboardings []domain.Onboarding
	err := r.db.WithContext(ctx).
		Preload("Employee").
		Preload("Mentor").
		Where("deleted_at IS NULL").
		Order("started_at DESC").
		Find(&onboardings).Error
	if err != nil {
		return nil, err
	}
	return onboardings, nil
}

func (r *onboardingRepository) GetDetails(ctx context.Context, id uint) (*domain.Onboarding, []domain.Task, []domain.WelcomeProgress, []domain.TrainingProgress, []domain.MentorAssessment, error) {
	onboarding, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, nil, nil, nil, nil, err
	}

	var tasks []domain.Task
	_ = r.db.WithContext(ctx).
		Where("onboarding_id = ?", id).
		Order("creation_date DESC").
		Find(&tasks).Error

	welcomeProgress, _ := r.EnsureWelcomeProgress(ctx, onboarding.EmployeeID)
	trainingProgress, _ := r.EnsureTrainingProgress(ctx, onboarding.EmployeeID)

	var assessments []domain.MentorAssessment
	_ = r.db.WithContext(ctx).
		Where("onboarding_id = ? AND deleted_at IS NULL", id).
		Order("assessment_date DESC").
		Find(&assessments).Error

	return onboarding, tasks, welcomeProgress, trainingProgress, assessments, nil
}

func (r *onboardingRepository) EnsureWelcomeProgress(ctx context.Context, employeeID uint) ([]domain.WelcomeProgress, error) {
	var contents []domain.WelcomeContent
	if err := r.db.WithContext(ctx).Where("deleted_at IS NULL").Order("id ASC").Find(&contents).Error; err != nil {
		return nil, err
	}

	var existing []domain.WelcomeProgress
	if err := r.db.WithContext(ctx).Where("employee_id = ?", employeeID).Find(&existing).Error; err != nil {
		return nil, err
	}

	existingMap := make(map[uint]domain.WelcomeProgress, len(existing))
	for _, wp := range existing {
		existingMap[wp.WelcomeContentID] = wp
	}

	for _, c := range contents {
		if _, found := existingMap[c.ID]; !found {
			newWP := domain.WelcomeProgress{
				EmployeeID:       employeeID,
				WelcomeContentID: c.ID,
				CompletedStatus:  "Не пройден",
			}
			_ = r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&newWP).Error
		}
	}

	var result []domain.WelcomeProgress
	err := r.db.WithContext(ctx).
		Preload("WelcomeContent").
		Joins("JOIN welcome_contents ON welcome_contents.id = welcome_progresses.welcome_content_id AND welcome_contents.deleted_at IS NULL").
		Where("welcome_progresses.employee_id = ?", employeeID).
		Order("welcome_progresses.welcome_content_id ASC").
		Find(&result).Error
	return result, err
}

func (r *onboardingRepository) ToggleWelcomeProgress(ctx context.Context, employeeID uint, welcomeContentID uint) (*domain.WelcomeProgress, error) {
	var content domain.WelcomeContent
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", welcomeContentID).First(&content).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrWelcomeContentNotFound
		}
		return nil, err
	}

	var wp domain.WelcomeProgress
	err := r.db.WithContext(ctx).
		Where("employee_id = ? AND welcome_content_id = ?", employeeID, welcomeContentID).
		First(&wp).Error

	now := time.Now()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		wp = domain.WelcomeProgress{
			EmployeeID:       employeeID,
			WelcomeContentID: welcomeContentID,
			CompletedStatus:  "Пройден",
			CompletionDate:   &now,
		}
		if err := r.db.WithContext(ctx).Create(&wp).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else {
		if wp.CompletedStatus == "Пройден" {
			wp.CompletedStatus = "Не пройден"
			wp.CompletionDate = nil
		} else {
			wp.CompletedStatus = "Пройден"
			wp.CompletionDate = &now
		}
		if err := r.db.WithContext(ctx).Save(&wp).Error; err != nil {
			return nil, err
		}
	}

	wp.WelcomeContent = &content
	return &wp, nil
}

func (r *onboardingRepository) CreateWelcomeContent(ctx context.Context, content *domain.WelcomeContent) error {
	return r.db.WithContext(ctx).Create(content).Error
}

func (r *onboardingRepository) EnsureTrainingProgress(ctx context.Context, employeeID uint) ([]domain.TrainingProgress, error) {
	var templates []domain.TrainingTemplate
	if err := r.db.WithContext(ctx).Where("deleted_at IS NULL").Order("order_number ASC, id ASC").Find(&templates).Error; err != nil {
		return nil, err
	}

	var existing []domain.TrainingProgress
	if err := r.db.WithContext(ctx).Where("employee_id = ?", employeeID).Find(&existing).Error; err != nil {
		return nil, err
	}

	existingMap := make(map[uint]domain.TrainingProgress, len(existing))
	for _, tp := range existing {
		existingMap[tp.TrainingTemplateID] = tp
	}

	for _, t := range templates {
		if _, found := existingMap[t.ID]; !found {
			newTP := domain.TrainingProgress{
				EmployeeID:         employeeID,
				TrainingTemplateID: t.ID,
				CompletedStatus:    "Не пройден",
			}
			_ = r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&newTP).Error
		}
	}

	var result []domain.TrainingProgress
	err := r.db.WithContext(ctx).
		Preload("TrainingTemplate").
		Joins("JOIN training_templates ON training_templates.id = training_progresses.training_template_id AND training_templates.deleted_at IS NULL").
		Where("training_progresses.employee_id = ?", employeeID).
		Order("training_progresses.training_template_id ASC").
		Find(&result).Error
	return result, err
}

func (r *onboardingRepository) ToggleTrainingProgress(ctx context.Context, employeeID uint, trainingTemplateID uint) (*domain.TrainingProgress, error) {
	var template domain.TrainingTemplate
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", trainingTemplateID).First(&template).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrTrainingTemplateNotFound
		}
		return nil, err
	}

	var tp domain.TrainingProgress
	err := r.db.WithContext(ctx).
		Where("employee_id = ? AND training_template_id = ?", employeeID, trainingTemplateID).
		First(&tp).Error

	now := time.Now()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		tp = domain.TrainingProgress{
			EmployeeID:         employeeID,
			TrainingTemplateID: trainingTemplateID,
			CompletedStatus:    "Пройден",
			CompletionDate:     &now,
		}
		if err := r.db.WithContext(ctx).Create(&tp).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else {
		if tp.CompletedStatus == "Пройден" {
			tp.CompletedStatus = "Не пройден"
			tp.CompletionDate = nil
		} else {
			tp.CompletedStatus = "Пройден"
			tp.CompletionDate = &now
		}
		if err := r.db.WithContext(ctx).Save(&tp).Error; err != nil {
			return nil, err
		}
	}

	tp.TrainingTemplate = &template
	return &tp, nil
}

func (r *onboardingRepository) CreateTrainingTemplate(ctx context.Context, template *domain.TrainingTemplate) error {
	return r.db.WithContext(ctx).Create(template).Error
}

func (r *onboardingRepository) SeedInitialData(ctx context.Context) error {
	// 1. Seed Mentors if none
	var mentorCount int64
	r.db.WithContext(ctx).Model(&domain.Mentor{}).Count(&mentorCount)
	if mentorCount == 0 {
		mentors := []domain.Mentor{
			{FullName: "Александр Смирнов (Team Lead)", Email: "smirnov@company.ru", Phone: "+7 (900) 111-22-33"},
			{FullName: "Елена Васильева (Senior Developer)", Email: "vasilieva@company.ru", Phone: "+7 (900) 444-55-66"},
			{FullName: "Дмитрий Кузнецов (Tech Lead)", Email: "kuznetsov@company.ru", Phone: "+7 (900) 777-88-99"},
		}
		for i := range mentors {
			_ = r.db.WithContext(ctx).Create(&mentors[i]).Error
		}
	}

	// 2. Seed Welcome Contents if none
	var welcomeCount int64
	r.db.WithContext(ctx).Model(&domain.WelcomeContent{}).Where("deleted_at IS NULL").Count(&welcomeCount)
	if welcomeCount == 0 {
		welcomeTopics := []domain.WelcomeContent{
			{
				Topic:      "Знакомство с компанией и корпоративной культурой",
				Content:    "История создания компании, миссия, ключевые ценности и правила открытой командной коммуникации.",
				FileName:   "company-guide.pdf",
				FileFormat: "document",
				FilePath:   "https://company.example.com/docs/culture",
			},
			{
				Topic:      "Организационная структура и ключевые контакты",
				Content:    "Схема отделов, руководство компании, порядок взаимодействия с HR, бухгалтерией и Helpdesk.",
				FileName:   "org-structure.png",
				FileFormat: "document",
				FilePath:   "https://company.example.com/docs/structure",
			},
			{
				Topic:      "Рабочее место и корпоративные доступы",
				Content:    "Настройка учетной записи, корпоративная почта, корпоративный чат, VPN и выдача доступов в Jira / Confluence.",
				FileName:   "access-setup-instructions.pdf",
				FileFormat: "link",
				FilePath:   "https://wiki.example.com/it/onboarding-access",
			},
			{
				Topic:      "Информационная безопасность и регламенты",
				Content:    "Правила обращения с конфиденциальными данными, политика паролей, 2FA и предотвращение фишинговых атак.",
				FileName:   "security-intro.mp4",
				FileFormat: "video",
				FilePath:   "https://video.example.com/security/intro",
			},
			{
				Topic:      "Регламент адаптации и критерии испытательного срока",
				Content:    "Этапы онбординга, регулярные встречи 1-on-1 с ментором, контрольные чекпоинты (1 месяц, 2 месяца, финальная оценка).",
				FileName:   "probation-rules.docx",
				FileFormat: "document",
				FilePath:   "https://hr.example.com/probation/rules",
			},
		}
		for i := range welcomeTopics {
			_ = r.db.WithContext(ctx).Create(&welcomeTopics[i]).Error
		}
	}

	// 3. Seed Training Templates if none
	var trainingCount int64
	r.db.WithContext(ctx).Model(&domain.TrainingTemplate{}).Where("deleted_at IS NULL").Count(&trainingCount)
	if trainingCount == 0 {
		trainings := []domain.TrainingTemplate{
			{
				MaterialName: "Архитектура микросервисов и API соглашения",
				Description:  "Гайдлайн по структуре сервисов, REST API контракты, Swagger документация и соглашения об именовании.",
				FileFormat:   "link",
				FilePath:     "https://wiki.example.com/arch/microservices",
				IsRequired:   true,
				OrderNumber:  1,
			},
			{
				MaterialName: "Практикум: Git Flow, мерж-реквесты и CI/CD пайплайны",
				Description:  "Обучающее видео: создание веток, стандарты коммитов Conventional Commits, процесс ревью и автоматический деплой.",
				FileName:     "gitflow-workshop.mp4",
				FileFormat:   "video",
				FilePath:     "https://video.example.com/trainings/git-flow-workshop",
				IsRequired:   true,
				OrderNumber:  2,
			},
			{
				MaterialName: "Работа с базами данных PostgreSQL и миграциями",
				Description:  "Схема базы данных проекта, проектирование индексов, оптимизация запросов и регламент миграций.",
				FileName:     "postgres-handbook.pdf",
				FileFormat:   "document",
				FilePath:     "https://company.example.com/materials/db-guidelines.pdf",
				IsRequired:   false,
				OrderNumber:  3,
			},
			{
				MaterialName: "Регламент проведения Code Review и Checklist качества",
				Description:  "Стандарты написания тестов, проверка покрытия, линтеры и безопасность кода перед отправкой в продакшн.",
				FileFormat:   "link",
				FilePath:     "https://notion.example.com/engineering/code-review",
				IsRequired:   true,
				OrderNumber:  4,
			},
		}
		for i := range trainings {
			_ = r.db.WithContext(ctx).Create(&trainings[i]).Error
		}
	}

	// 4. Seed an Employee and Onboarding if none exists
	var employeeCount int64
	r.db.WithContext(ctx).Model(&domain.Employee{}).Where("deleted_at IS NULL").Count(&employeeCount)
	if employeeCount == 0 {
		var firstMentor domain.Mentor
		if err := r.db.WithContext(ctx).First(&firstMentor).Error; err == nil {
			starterEmp := domain.Employee{
				FullName:    "Далер Самадов",
				YearOfBirth: 2001,
				Phone:       "+7 (999) 123-45-67",
				Email:       "daler.samadov@company.ru",
				MentorID:    &firstMentor.ID,
				IsActive:    true,
			}
			if err := r.db.WithContext(ctx).Create(&starterEmp).Error; err == nil {
				now := time.Now()
				starterOnboarding := domain.Onboarding{
					EmployeeID: starterEmp.ID,
					MentorID:   &firstMentor.ID,
					StartedAt:  now,
					Status:     "Онбординг запущен",
				}
				if err := r.db.WithContext(ctx).Create(&starterOnboarding).Error; err == nil {
					_, _ = r.EnsureWelcomeProgress(ctx, starterEmp.ID)
					_, _ = r.EnsureTrainingProgress(ctx, starterEmp.ID)
				}
			}
		}
	}

	return nil
}
