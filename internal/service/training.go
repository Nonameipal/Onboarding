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

func (s *onboardingService) AddTrainingMaterial(ctx context.Context, onboardingID uint, req dto.CreateTrainingMaterialRequest) (*dto.TrainingProgressResponse, error) {
	materialName := strings.TrimSpace(req.MaterialName)
	if onboardingID == 0 || materialName == "" {
		return nil, errs.ErrInvalidInput
	}

	onboarding, err := s.onboardingRepo.GetByID(ctx, onboardingID)
	if err != nil {
		return nil, err
	}

	format := strings.TrimSpace(req.FileFormat)
	if format == "" {
		format = "link"
	}

	template := domain.TrainingTemplate{
		MaterialName: materialName,
		Description:  strings.TrimSpace(req.Description),
		FileName:     strings.TrimSpace(req.FileName),
		FileFormat:   format,
		FilePath:     strings.TrimSpace(req.FilePath),
		IsRequired:   req.IsRequired,
		OrderNumber:  100,
	}

	if err := s.onboardingRepo.CreateTrainingTemplate(ctx, &template); err != nil {
		return nil, err
	}

	// Ensure progress is created for this employee
	list, err := s.onboardingRepo.EnsureTrainingProgress(ctx, onboarding.EmployeeID)
	if err != nil {
		return nil, err
	}

	for _, item := range list {
		if item.TrainingTemplateID == template.ID {
			return &dto.TrainingProgressResponse{
				ID:                 item.ID,
				TrainingTemplateID: template.ID,
				MaterialName:       template.MaterialName,
				Description:        template.Description,
				FileName:           template.FileName,
				FileFormat:         template.FileFormat,
				FilePath:           template.FilePath,
				IsRequired:         template.IsRequired,
				CompletedStatus:    item.CompletedStatus,
				CompletionDate:     item.CompletionDate,
			}, nil
		}
	}

	return &dto.TrainingProgressResponse{
		TrainingTemplateID: template.ID,
		MaterialName:       template.MaterialName,
		Description:        template.Description,
		FileName:           template.FileName,
		FileFormat:         template.FileFormat,
		FilePath:           template.FilePath,
		IsRequired:         template.IsRequired,
		CompletedStatus:    "Не пройден",
	}, nil
}

func (s *onboardingService) UpdateTrainingTemplate(ctx context.Context, id uint, req dto.UpdateTrainingMaterialRequest) (*dto.TrainingProgressResponse, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}

	materialName := strings.TrimSpace(req.MaterialName)
	if materialName == "" {
		return nil, errs.ErrInvalidInput
	}

	format := strings.TrimSpace(req.FileFormat)
	if format == "" {
		format = "link"
	}

	template := domain.TrainingTemplate{
		MaterialName: materialName,
		Description:  strings.TrimSpace(req.Description),
		FileName:     strings.TrimSpace(req.FileName),
		FileFormat:   format,
		FilePath:     strings.TrimSpace(req.FilePath),
		IsRequired:   req.IsRequired,
	}

	if err := s.onboardingRepo.UpdateTrainingTemplate(ctx, id, &template); err != nil {
		return nil, err
	}

	return &dto.TrainingProgressResponse{
		TrainingTemplateID: id,
		MaterialName:       template.MaterialName,
		Description:        template.Description,
		FileName:           template.FileName,
		FileFormat:         template.FileFormat,
		FilePath:           template.FilePath,
		IsRequired:         template.IsRequired,
		CompletedStatus:    "Не пройден",
	}, nil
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
	for _, t := range templates {
		result = append(result, dto.TrainingTemplateResponse{
			ID:           t.ID,
			MaterialName: t.MaterialName,
			Description:  t.Description,
			FileName:     t.FileName,
			FileFormat:   t.FileFormat,
			FilePath:     t.FilePath,
			IsRequired:   t.IsRequired,
			OrderNumber:  t.OrderNumber,
		})
	}
	return result, nil
}
