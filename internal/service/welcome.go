package service

import (
	"context"
	"strings"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

func (s *onboardingService) GetWelcomeSection(ctx context.Context, onboardingID uint) (*dto.WelcomeSectionResponse, error) {
	if onboardingID == 0 {
		return nil, errs.ErrInvalidInput
	}

	onboarding, err := s.onboardingRepo.GetByID(ctx, onboardingID)
	if err != nil {
		return nil, err
	}

	welcomeProgress, err := s.onboardingRepo.EnsureWelcomeProgress(ctx, onboarding.EmployeeID)
	if err != nil {
		return nil, err
	}

	percent, doneCount, totalCount := calculateProgress(welcomeProgress, nil)

	topics := make([]dto.WelcomeProgressResponse, 0, len(welcomeProgress))
	for _, w := range welcomeProgress {
		item := dto.WelcomeProgressResponse{
			ID:               w.ID,
			WelcomeContentID: w.WelcomeContentID,
			CompletedStatus:  w.CompletedStatus,
			CompletionDate:   w.CompletionDate,
		}
		if w.WelcomeContent != nil {
			item.Topic = w.WelcomeContent.Topic
			item.Content = w.WelcomeContent.Content
			item.FileName = w.WelcomeContent.FileName
			item.FileFormat = w.WelcomeContent.FileFormat
			item.FilePath = w.WelcomeContent.FilePath
		}
		topics = append(topics, item)
	}

	return &dto.WelcomeSectionResponse{
		OnboardingID:   onboarding.ID,
		EmployeeID:     onboarding.EmployeeID,
		TotalTopics:    totalCount,
		CompletedCount: doneCount,
		Percent:        percent,
		Topics:         topics,
	}, nil
}

func (s *onboardingService) ToggleWelcomeProgress(ctx context.Context, onboardingID uint, welcomeContentID uint) (*dto.ToggleWelcomeResponse, error) {
	if onboardingID == 0 || welcomeContentID == 0 {
		return nil, errs.ErrInvalidInput
	}

	onboarding, err := s.onboardingRepo.GetByID(ctx, onboardingID)
	if err != nil {
		return nil, err
	}

	wp, err := s.onboardingRepo.ToggleWelcomeProgress(ctx, onboarding.EmployeeID, welcomeContentID)
	if err != nil {
		return nil, err
	}

	allWP, _ := s.onboardingRepo.EnsureWelcomeProgress(ctx, onboarding.EmployeeID)
	allTP, _ := s.onboardingRepo.EnsureTrainingProgress(ctx, onboarding.EmployeeID)

	percent, doneCount, totalCount := calculateProgress(allWP, nil)
	overall := calculateCombined(allWP, allTP)

	return &dto.ToggleWelcomeResponse{
		WelcomeContentID: wp.WelcomeContentID,
		CompletedStatus:  wp.CompletedStatus,
		CompletionDate:   wp.CompletionDate,
		TotalTopics:      totalCount,
		CompletedCount:   doneCount,
		Percent:          percent,
		OverallProgress:  overall,
	}, nil
}

func (s *onboardingService) CreateWelcomeContent(ctx context.Context, req dto.CreateWelcomeContentRequest) (*dto.WelcomeProgressResponse, error) {
	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		return nil, errs.ErrInvalidInput
	}

	format := strings.TrimSpace(req.FileFormat)
	if format == "" {
		format = "link"
	}

	content := domain.WelcomeContent{
		Topic:      topic,
		Content:    strings.TrimSpace(req.Content),
		FileName:   strings.TrimSpace(req.FileName),
		FileFormat: format,
		FilePath:   strings.TrimSpace(req.FilePath),
	}

	if err := s.onboardingRepo.CreateWelcomeContent(ctx, &content); err != nil {
		return nil, err
	}

	return &dto.WelcomeProgressResponse{
		WelcomeContentID: content.ID,
		Topic:            content.Topic,
		Content:          content.Content,
		FileName:         content.FileName,
		FileFormat:       content.FileFormat,
		FilePath:         content.FilePath,
		CompletedStatus:  "Не пройден",
	}, nil
}

func (s *onboardingService) UpdateWelcomeContent(
	ctx context.Context,
	id uint,
	req dto.UpdateWelcomeContentRequest,
) (*dto.WelcomeProgressResponse, error) {

	if id == 0 {
		return nil, errs.ErrInvalidInput
	}

	topic := strings.TrimSpace(req.Topic)
	if topic == "" {
		return nil, errs.ErrInvalidInput
	}

	format := strings.TrimSpace(req.FileFormat)
	if format == "" {
		format = "link"
	}

	content := domain.WelcomeContent{
		Topic:      topic,
		Content:    strings.TrimSpace(req.Content),
		FileName:   strings.TrimSpace(req.FileName),
		FileFormat: format,
		FilePath:   strings.TrimSpace(req.FilePath),
	}

	if err := s.onboardingRepo.UpdateWelcomeContent(ctx, id, &content); err != nil {
		return nil, err
	}

	return &dto.WelcomeProgressResponse{
		WelcomeContentID: id,
		Topic:            content.Topic,
		Content:          content.Content,
		FileName:         content.FileName,
		FileFormat:       content.FileFormat,
		FilePath:         content.FilePath,
		CompletedStatus:  "Не пройден",
	}, nil
}

func (s *onboardingService) DeleteWelcomeContent(
	ctx context.Context,
	id uint,
) error {

	if id == 0 {
		return errs.ErrInvalidInput
	}

	if err := s.onboardingRepo.DeleteWelcomeContent(ctx, id); err != nil {
		return err
	}

	return nil
}

func (s *onboardingService) ListWelcomeContents(ctx context.Context) ([]dto.WelcomeContentResponse, error) {
	contents, err := s.onboardingRepo.ListWelcomeContents(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]dto.WelcomeContentResponse, 0, len(contents))
	for _, c := range contents {
		result = append(result, dto.WelcomeContentResponse{
			ID:         c.ID,
			Topic:      c.Topic,
			Content:    c.Content,
			FileName:   c.FileName,
			FileFormat: c.FileFormat,
			FilePath:   c.FilePath,
		})
	}
	return result, nil
}