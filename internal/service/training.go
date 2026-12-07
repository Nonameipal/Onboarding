package service

import (
	"context"
	"strings"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

func (s *onboardingService) GetTrainingSection(ctx context.Context, onboardingID uint) (*dto.TrainingSectionResponse, error) {
	if onboardingID == 0 {
		return nil, errs.ErrInvalidInput
	}

	onboarding, err := s.onboardingRepo.GetByID(ctx, onboardingID)
	if err != nil {
		return nil, err
	}

	trainingProgress, err := s.onboardingRepo.EnsureTrainingProgress(ctx, onboarding.EmployeeID)
	if err != nil {
		return nil, err
	}

	percent, doneCount, totalCount := calculateProgress(nil, trainingProgress)

	materials := make([]dto.TrainingProgressResponse, 0, len(trainingProgress))
	for _, tp := range trainingProgress {
		item := dto.TrainingProgressResponse{
			ID:                 tp.ID,
			TrainingTemplateID: tp.TrainingTemplateID,
			CompletedStatus:    tp.CompletedStatus,
			Score:              tp.Score,
			CompletionDate:     tp.CompletionDate,
		}
		if tp.TrainingTemplate != nil {
			item.MaterialName = tp.TrainingTemplate.MaterialName
			item.Description = tp.TrainingTemplate.Description
			item.FileName = tp.TrainingTemplate.FileName
			item.FileFormat = tp.TrainingTemplate.FileFormat
			item.FilePath = tp.TrainingTemplate.FilePath
			item.IsRequired = tp.TrainingTemplate.IsRequired
		}
		materials = append(materials, item)
	}

	return &dto.TrainingSectionResponse{
		OnboardingID:   onboarding.ID,
		EmployeeID:     onboarding.EmployeeID,
		TotalMaterials: totalCount,
		CompletedCount: doneCount,
		Percent:        percent,
		Materials:      materials,
	}, nil
}

func (s *onboardingService) ToggleTrainingProgress(ctx context.Context, onboardingID uint, trainingTemplateID uint) (*dto.ToggleTrainingResponse, error) {
	if onboardingID == 0 || trainingTemplateID == 0 {
		return nil, errs.ErrInvalidInput
	}

	onboarding, err := s.onboardingRepo.GetByID(ctx, onboardingID)
	if err != nil {
		return nil, err
	}

	tp, err := s.onboardingRepo.ToggleTrainingProgress(ctx, onboarding.EmployeeID, trainingTemplateID)
	if err != nil {
		return nil, err
	}

	allWP, _ := s.onboardingRepo.EnsureWelcomeProgress(ctx, onboarding.EmployeeID)
	allTP, _ := s.onboardingRepo.EnsureTrainingProgress(ctx, onboarding.EmployeeID)

	percent, doneCount, totalCount := calculateProgress(nil, allTP)
	overall := calculateCombined(allWP, allTP)

	return &dto.ToggleTrainingResponse{
		TrainingTemplateID: tp.TrainingTemplateID,
		CompletedStatus:    tp.CompletedStatus,
		CompletionDate:     tp.CompletionDate,
		TotalMaterials:     totalCount,
		CompletedCount:     doneCount,
		Percent:            percent,
		OverallProgress:    overall,
	}, nil
}

// CreateTrainingTemplate — новый материал тренинга; он появится у всех новичков.
func (s *onboardingService) CreateTrainingTemplate(ctx context.Context, input domain.TrainingTemplateInput) (*dto.TrainingTemplateResponse, error) {
	name, _, err := requiredText(input.MaterialName, true)
	if err != nil {
		return nil, err
	}
	if err := s.checkAttachment(input.Attachment); err != nil {
		return nil, err
	}

	template := domain.TrainingTemplate{MaterialName: name}
	applyTrainingFields(&template, input)
	if err := s.applyAttachment(ctx, input.Attachment, fileFields{&template.FileName, &template.FileFormat, &template.FilePath}); err != nil {
		return nil, err
	}
	if err := s.onboardingRepo.CreateTrainingTemplate(ctx, &template); err != nil {
		return nil, err
	}
	resp := toTrainingTemplateResponse(&template)
	return &resp, nil
}

// UpdateTrainingTemplate — частичная правка: меняются только переданные поля.
func (s *onboardingService) UpdateTrainingTemplate(ctx context.Context, id uint, input domain.TrainingTemplateInput) (*dto.TrainingTemplateResponse, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}
	name, nameSet, err := requiredText(input.MaterialName, false)
	if err != nil {
		return nil, err
	}
	if err := s.checkAttachment(input.Attachment); err != nil {
		return nil, err
	}
	template, err := s.onboardingRepo.GetTrainingTemplateByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if nameSet {
		template.MaterialName = name
	}
	applyTrainingFields(template, input)
	if err := s.applyAttachment(ctx, input.Attachment, fileFields{&template.FileName, &template.FileFormat, &template.FilePath}); err != nil {
		return nil, err
	}
	if err := s.onboardingRepo.UpdateTrainingTemplate(ctx, template); err != nil {
		return nil, err
	}
	resp := toTrainingTemplateResponse(template)
	return &resp, nil
}

func applyTrainingFields(t *domain.TrainingTemplate, input domain.TrainingTemplateInput) {
	if input.Description != nil {
		t.Description = strings.TrimSpace(*input.Description)
	}
	if input.IsRequired != nil {
		t.IsRequired = *input.IsRequired
	}
	if input.OrderNumber != nil {
		t.OrderNumber = *input.OrderNumber
	}
}

func toTrainingTemplateResponse(t *domain.TrainingTemplate) dto.TrainingTemplateResponse {
	return dto.TrainingTemplateResponse{
		ID:           t.ID,
		MaterialName: t.MaterialName,
		Description:  t.Description,
		FileName:     t.FileName,
		FileFormat:   t.FileFormat,
		FilePath:     t.FilePath,
		IsRequired:   t.IsRequired,
		OrderNumber:  t.OrderNumber,
	}
}

func (s *onboardingService) DeleteTrainingTemplate(ctx context.Context, id uint) error {
	if id == 0 {
		return errs.ErrInvalidInput
	}
	return s.onboardingRepo.DeleteTrainingTemplate(ctx, id)
}

func (s *onboardingService) ListTrainingTemplates(ctx context.Context) ([]dto.TrainingTemplateResponse, error) {
	templates, err := s.onboardingRepo.ListTrainingTemplates(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]dto.TrainingTemplateResponse, 0, len(templates))
	for i := range templates {
		result = append(result, toTrainingTemplateResponse(&templates[i]))
	}
	return result, nil
}
