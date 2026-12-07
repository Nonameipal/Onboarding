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

func (s *onboardingService) CreateWelcomeContent(ctx context.Context, input domain.WelcomeContentInput) (*dto.WelcomeContentResponse, error) {
	topic, _, err := requiredText(input.Topic, true)
	if err != nil {
		return nil, err
	}
	if err := s.checkAttachment(input.Attachment); err != nil {
		return nil, err
	}

	content := domain.WelcomeContent{Topic: topic}
	if input.Content != nil {
		content.Content = strings.TrimSpace(*input.Content)
	}
	if err := s.applyAttachment(ctx, input.Attachment, fileFields{&content.FileName, &content.FileFormat, &content.FilePath}); err != nil {
		return nil, err
	}
	if err := s.onboardingRepo.CreateWelcomeContent(ctx, &content); err != nil {
		return nil, err
	}
	resp := toWelcomeContentResponse(&content)
	return &resp, nil
}

// UpdateWelcomeContent — частичная правка: меняются только переданные поля.
func (s *onboardingService) UpdateWelcomeContent(ctx context.Context, id uint, input domain.WelcomeContentInput) (*dto.WelcomeContentResponse, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}
	topic, topicSet, err := requiredText(input.Topic, false)
	if err != nil {
		return nil, err
	}
	if err := s.checkAttachment(input.Attachment); err != nil {
		return nil, err
	}
	content, err := s.onboardingRepo.GetWelcomeContentByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if topicSet {
		content.Topic = topic
	}
	if input.Content != nil {
		content.Content = strings.TrimSpace(*input.Content)
	}
	if err := s.applyAttachment(ctx, input.Attachment, fileFields{&content.FileName, &content.FileFormat, &content.FilePath}); err != nil {
		return nil, err
	}
	if err := s.onboardingRepo.UpdateWelcomeContent(ctx, content); err != nil {
		return nil, err
	}
	resp := toWelcomeContentResponse(content)
	return &resp, nil
}

func toWelcomeContentResponse(c *domain.WelcomeContent) dto.WelcomeContentResponse {
	return dto.WelcomeContentResponse{
		ID:         c.ID,
		Topic:      c.Topic,
		Content:    c.Content,
		FileName:   c.FileName,
		FileFormat: c.FileFormat,
		FilePath:   c.FilePath,
	}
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
	for i := range contents {
		result = append(result, toWelcomeContentResponse(&contents[i]))
	}
	return result, nil
}