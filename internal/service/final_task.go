package service

import (
	"context"
	"math"
	"time"

	"Onboarding/internal/delivery/dto"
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
