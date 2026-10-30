package repository

import (
	"context"
	"errors"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
	"Onboarding/internal/service/ports"

	"gorm.io/gorm"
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

func (r *onboardingRepository) GetFinalTestQuestions(ctx context.Context) ([]domain.Question, error) {
	_ = r.db.WithContext(ctx).AutoMigrate(&domain.Question{}, &domain.Option{}, &domain.Onboarding{})

	var questions []domain.Question
	err := r.db.WithContext(ctx).Preload("Options").Find(&questions).Error
	if err != nil {
		return nil, err
	}

	if len(questions) == 0 {
		defaultQuestions := []domain.Question{
			{
				Text: "Какова основная цель процесса онбординга в компании?",
				Options: []domain.Option{
					{Text: "Быстрая адаптация нового сотрудника и погружение в рабочие процессы компании", IsCorrect: true},
					{Text: "Проверка навыков скорочтения регламентов и инструкций", IsCorrect: false},
					{Text: "Обязательное заполнение всех бумажных формуляров в первый день", IsCorrect: false},
				},
			},
			{
				Text: "К кому новичок в первую очередь обращается при возникновении профессиональных вопросов во время адаптации?",
				Options: []domain.Option{
					{Text: "К назначенному ментору/наставнику", IsCorrect: true},
					{Text: "В службу технической поддержки провайдера", IsCorrect: false},
					{Text: "К генеральному директору компании напрямую", IsCorrect: false},
				},
			},
			{
				Text: "Что является ключевым критерием успешного прохождения испытательного срока?",
				Options: []domain.Option{
					{Text: "Выполнение поставленных задач онбординга и положительная оценка ментора", IsCorrect: true},
					{Text: "Отсутствие больничных листов в первые 3 месяца", IsCorrect: false},
					{Text: "Приход на рабочее место раньше всех сотрудников отдела", IsCorrect: false},
				},
			},
			{
				Text: "Какое основное правило информационной безопасности при работе с корпоративными данными?",
				Options: []domain.Option{
					{Text: "Использование сложных паролей, 2FA и запрет передачи учетных данных третьим лицам", IsCorrect: true},
					{Text: "Хранение паролей в текстовом файле на общем диске", IsCorrect: false},
					{Text: "Пересылка рабочих доступов в общедоступные чаты", IsCorrect: false},
				},
			},
			{
				Text: "Что происходит после того, как ментор выставляет решение 'Онбординг успешно пройден'?",
				Options: []domain.Option{
					{Text: "Новичок проходит финальное тестирование для закрепления результатов адаптации", IsCorrect: true},
					{Text: "Сотрудник переводится на другой проект без предупреждения", IsCorrect: false},
					{Text: "Испытательный срок автоматически продлевается еще на 3 месяца", IsCorrect: false},
				},
			},
		}

		for i := range defaultQuestions {
			if err := r.db.WithContext(ctx).Create(&defaultQuestions[i]).Error; err != nil {
				return nil, err
			}
		}

		err = r.db.WithContext(ctx).Preload("Options").Find(&questions).Error
		return questions, err
	}

	return questions, nil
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
	return r.db.WithContext(ctx).Model(onboarding).Updates(map[string]interface{}{
		"status":            onboarding.Status,
		"planned_end_date":  onboarding.PlannedEndDate,
		"actual_end_date":   onboarding.ActualEndDate,
		"extended_deadline": onboarding.ExtendedDeadline,
		"final_test_passed": onboarding.FinalTestPassed,
		"final_test_date":   onboarding.FinalTestDate,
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

func (r *onboardingRepository) CreateQuestion(ctx context.Context, question *domain.Question) error {
	return r.db.WithContext(ctx).Create(question).Error
}

func (r *onboardingRepository) UpdateQuestion(ctx context.Context, question *domain.Question) error {
	// Delete old options
	if err := r.db.WithContext(ctx).Where("question_id = ?", question.ID).Delete(&domain.Option{}).Error; err != nil {
		return err
	}
	// Update question text
	if err := r.db.WithContext(ctx).Model(&domain.Question{}).Where("id = ?", question.ID).Update("text", question.Text).Error; err != nil {
		return err
	}
	// Create new options
	for i := range question.Options {
		question.Options[i].QuestionID = question.ID
		if err := r.db.WithContext(ctx).Create(&question.Options[i]).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *onboardingRepository) DeleteQuestion(ctx context.Context, id uint) error {
	// Delete options first
	if err := r.db.WithContext(ctx).Where("question_id = ?", id).Delete(&domain.Option{}).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&domain.Question{}).Error
}
