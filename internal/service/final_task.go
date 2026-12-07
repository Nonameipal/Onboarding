package service

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

func (s *onboardingService) GetFinalTest(ctx context.Context, onboardingID uint) ([]dto.FinalTestQuestion, error) {
	onboarding, err := s.onboardingRepo.GetByID(ctx, onboardingID)
	if err != nil {
		return nil, err
	}

	// По ТЗ: тест становится доступным после решения "Онбординг успешно пройден"
	if onboarding.Status != dto.DecisionPassed && onboarding.Status != "Онбординг успешно завершен" {
		return nil, errs.ErrFinalTestNotAvailable
	}

	questions, err := s.onboardingRepo.GetFinalTestQuestions(ctx)
	if err != nil {
		return nil, err
	}

	var res []dto.FinalTestQuestion
	for _, q := range questions {
		item := dto.FinalTestQuestion{ID: q.ID, Text: q.Text, Options: make([]dto.TestOptionItem, 0, len(q.Options))}
		for _, opt := range q.Options {
			item.Options = append(item.Options, dto.TestOptionItem{ID: opt.ID, Text: opt.Text})
		}
		res = append(res, item)
	}
	return res, nil
}

func (s *onboardingService) SubmitFinalTest(ctx context.Context, onboardingID uint, req dto.SubmitTestRequest) (*dto.TestResultResponse, error) {
	onboarding, err := s.onboardingRepo.GetByID(ctx, onboardingID)
	if err != nil {
		return nil, err
	}

	if onboarding.Status != dto.DecisionPassed && onboarding.Status != "Онбординг успешно завершен" {
		return nil, errs.ErrFinalTestNotAvailable
	}

	questions, err := s.onboardingRepo.GetFinalTestQuestions(ctx)
	if err != nil {
		return nil, err
	}

	correctCount := 0
	for _, q := range questions {
		if chosenOptID, ok := req.Answers[q.ID]; ok {
			for _, opt := range q.Options {
				if opt.ID == chosenOptID && opt.IsCorrect {
					correctCount++
					break
				}
			}
		}
	}

	total := len(questions)
	score := 0
	passed := false
	if total > 0 {
		score = int(math.Round(float64(correctCount) / float64(total) * 100))
		passed = score >= 80
	}

	onboarding.FinalTestPassed = passed
	now := time.Now()
	onboarding.FinalTestDate = &now
	onboarding.UpdatedAt = now

	statusText := "Тест не сдан (требуется пересдача)"
	if passed {
		onboarding.Status = "Онбординг успешно завершен"
		statusText = "Онбординг успешно завершен"
	}
	_ = s.onboardingRepo.Update(ctx, onboarding)

	return &dto.TestResultResponse{
		Status:         statusText,
		Passed:         passed,
		CorrectCount:   correctCount,
		TotalQuestions: total,
		ScorePercent:   score,
	}, nil
}

func (s *onboardingService) ResetFinalTest(ctx context.Context, onboardingID uint) (*dto.ResetTestResponse, error) {
	onboarding, err := s.onboardingRepo.GetByID(ctx, onboardingID)
	if err != nil {
		return nil, err
	}

	// Разрешаем сброс только если тест не сдан (не набрал 80%)
	if onboarding.FinalTestPassed {
		return nil, errs.ErrFinalTestResetNotAllowed
	}

	// Если тест ещё не сдавался — тоже нет смысла сбрасывать
	if onboarding.FinalTestDate == nil {
		return nil, errs.ErrFinalTestResetNotAllowed
	}

	onboarding.FinalTestPassed = false
	onboarding.FinalTestDate = nil
	onboarding.Status = dto.DecisionPassed
	now := time.Now()
	onboarding.UpdatedAt = now

	if err := s.onboardingRepo.Update(ctx, onboarding); err != nil {
		return nil, err
	}

	return &dto.ResetTestResponse{
		Status:  "reset",
		Message: "Тест сброшен, новичок может пересдать",
	}, nil
}

// ListQuestions — все вопросы теста с правильными ответами (для HR).
func (s *onboardingService) ListQuestions(ctx context.Context) ([]dto.QuestionResponse, error) {
	questions, err := s.onboardingRepo.GetFinalTestQuestions(ctx)
	if err != nil {
		return nil, err
	}
	sort.Slice(questions, func(i, j int) bool { return questions[i].ID < questions[j].ID })

	result := make([]dto.QuestionResponse, 0, len(questions))
	for _, q := range questions {
		item := dto.QuestionResponse{ID: q.ID, Text: q.Text, Options: make([]dto.QuestionOptionResp, 0, len(q.Options))}
		sort.Slice(q.Options, func(i, j int) bool { return q.Options[i].ID < q.Options[j].ID })
		for _, o := range q.Options {
			item.Options = append(item.Options, dto.QuestionOptionResp{ID: o.ID, Text: o.Text, IsCorrect: o.IsCorrect})
		}
		result = append(result, item)
	}
	return result, nil
}

func (s *onboardingService) CreateQuestion(ctx context.Context, req dto.CreateQuestionRequest) (*dto.QuestionResponse, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" || len(req.Options) == 0 {
		return nil, errs.ErrInvalidInput
	}

	question := domain.Question{
		Text:    text,
		Options: make([]domain.Option, 0, len(req.Options)),
	}
	for _, o := range req.Options {
		question.Options = append(question.Options, domain.Option{
			Text:      strings.TrimSpace(o.Text),
			IsCorrect: o.IsCorrect,
		})
	}

	if err := s.onboardingRepo.CreateQuestion(ctx, &question); err != nil {
		return nil, err
	}

	resp := &dto.QuestionResponse{
		ID:      question.ID,
		Text:    question.Text,
		Options: make([]dto.QuestionOptionResp, 0, len(question.Options)),
	}
	for _, o := range question.Options {
		resp.Options = append(resp.Options, dto.QuestionOptionResp{
			ID:        o.ID,
			Text:      o.Text,
			IsCorrect: o.IsCorrect,
		})
	}
	return resp, nil
}

func (s *onboardingService) UpdateQuestion(ctx context.Context, id uint, req dto.UpdateQuestionRequest) (*dto.QuestionResponse, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}

	text := strings.TrimSpace(req.Text)
	if text == "" {
		return nil, errs.ErrInvalidInput
	}

	// Check question exists
	questions, err := s.onboardingRepo.GetFinalTestQuestions(ctx)
	if err != nil {
		return nil, err
	}
	found := false
	for _, q := range questions {
		if q.ID == id {
			found = true
			break
		}
	}
	if !found {
		return nil, errs.ErrQuestionNotFound
	}

	question := domain.Question{
		ID:      id,
		Text:    text,
		Options: make([]domain.Option, 0, len(req.Options)),
	}
	for _, o := range req.Options {
		question.Options = append(question.Options, domain.Option{
			QuestionID: id,
			Text:       strings.TrimSpace(o.Text),
			IsCorrect:  o.IsCorrect,
		})
	}

	if err := s.onboardingRepo.UpdateQuestion(ctx, &question); err != nil {
		return nil, err
	}

	resp := &dto.QuestionResponse{
		ID:      question.ID,
		Text:    question.Text,
		Options: make([]dto.QuestionOptionResp, 0, len(question.Options)),
	}
	for _, o := range question.Options {
		resp.Options = append(resp.Options, dto.QuestionOptionResp{
			ID:        o.ID,
			Text:      o.Text,
			IsCorrect: o.IsCorrect,
		})
	}
	return resp, nil
}

func (s *onboardingService) DeleteQuestion(ctx context.Context, id uint) error {
	if id == 0 {
		return errs.ErrInvalidInput
	}

	// Check question exists
	questions, err := s.onboardingRepo.GetFinalTestQuestions(ctx)
	if err != nil {
		return err
	}
	found := false
	for _, q := range questions {
		if q.ID == id {
			found = true
			break
		}
	}
	if !found {
		return errs.ErrQuestionNotFound
	}

	return s.onboardingRepo.DeleteQuestion(ctx, id)
}
