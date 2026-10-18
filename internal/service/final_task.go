package service

import (
	"context"
	"math"
	"time"

	"Onboarding/internal/delivery/dto"
)

func (s *onboardingService) GetFinalTest(ctx context.Context, onboardingID uint) ([]dto.FinalTestQuestion, error) {
	if _, err := s.onboardingRepo.GetByID(ctx, onboardingID); err != nil {
		return nil, err
	}

	questions, err := s.onboardingRepo.GetFinalTestQuestions(ctx)
	if err != nil {
		return nil, err
	}

	var res []dto.FinalTestQuestion
	for _, q := range questions {
		item := dto.FinalTestQuestion{ID: q.ID, Text: q.Text, Options: make([]dto.TestOptionItem, 0)}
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
	if passed && onboarding.Status == "Онбординг запущен" {
		onboarding.Status = "Тест пройден, ожидание оценки"
	}
	_ = s.onboardingRepo.Update(ctx, onboarding)

	return &dto.TestResultResponse{Passed: passed, CorrectCount: correctCount, TotalQuestions: total, ScorePercent: score}, nil
}
