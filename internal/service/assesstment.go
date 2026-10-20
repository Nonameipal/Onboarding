package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

func (s *onboardingService) CreateManagerAssessment(ctx context.Context, onboardingID uint, req dto.CreateManagerAssessmentRequest) (*dto.ManagerAssessmentResponse, error) {
	if onboardingID == 0 {
		return nil, errs.ErrInvalidInput
	}

	decision := strings.TrimSpace(req.Decision)
	if decision == "" {
		return nil, errs.ErrInvalidInput
	}

	switch decision {
	case dto.DecisionPassed, dto.DecisionFailed, dto.DecisionExtended:
		// ok
	default:
		return nil, errs.ErrInvalidDecision
	}

	onboarding, err := s.onboardingRepo.GetByID(ctx, onboardingID)
	if err != nil {
		return nil, err
	}

	if decision == dto.DecisionExtended {
		if req.NewDate == nil {
			return nil, errs.ErrNewDateRequired
		}
		
		maxDate := onboarding.StartedAt.AddDate(0, 3, 0)
		if req.NewDate.After(maxDate) {
			return nil, errs.ErrDeadlineTooFar
		}
	}

	if onboarding.MentorID == nil || *onboarding.MentorID == 0 {
		return nil, errs.ErrOnboardingHasNoMentor
	}

	mentorID := *onboarding.MentorID
	mentorFullName := ""
	if onboarding.Mentor != nil {
		mentorFullName = onboarding.Mentor.FullName
	} else {
		mentor, err := s.mentorRepo.GetByID(ctx, mentorID)
		if err != nil {
			return nil, err
		}
		mentorFullName = mentor.FullName
	}

	now := time.Now()
	assessment := domain.MentorAssessment{
		OnboardingID:   onboardingID,
		MentorID:       *onboarding.MentorID,
		Comment:        strings.TrimSpace(req.Comment),
		Decision:       decision,
		NewDate:        req.NewDate,
		AssessmentDate: &now,
	}

	if err := s.assessmentRepo.Create(ctx, &assessment); err != nil {
		return nil, err
	}

	switch decision {
	case dto.DecisionPassed, dto.DecisionFailed:
		onboarding.Status = decision
		onboarding.ActualEndDate = &now
	case dto.DecisionExtended:
		onboarding.Status = decision
		onboarding.ExtendedDeadline = req.NewDate
		onboarding.PlannedEndDate = req.NewDate
	}
	onboarding.UpdatedAt = now

	// Сохраняем обновление статуса онбординга в БД (БАГ 1 - ФИКС)
	if err := s.onboardingRepo.Update(ctx, onboarding); err != nil {
		return nil, err
	}

	if onboarding.Mentor != nil {
		mentorFullName = onboarding.Mentor.FullName
	}

	return &dto.ManagerAssessmentResponse{
		ID:             assessment.ID,
		OnboardingID:   assessment.OnboardingID,
		MentorID:       assessment.MentorID,
		MentorFullName: mentorFullName,
		Comment:        assessment.Comment,
		Decision:       assessment.Decision,
		NewDate:        assessment.NewDate,
		AssessmentDate: assessment.AssessmentDate,
	}, nil
}

func (s *onboardingService) GetManagerAssessment(ctx context.Context, onboardingID uint) (*dto.ManagerAssessmentResponse, error) {
	if onboardingID == 0 {
		return nil, errs.ErrInvalidInput
	}

	assessment, err := s.assessmentRepo.GetLatestByOnboardingID(ctx, onboardingID)
	if err != nil {
		// Отдаем пустую форму с именем ментора при первом входе (БАГ 3 - ФИКС)
		if errors.Is(err, errs.ErrAssessmentNotFound) {
			onboarding, oErr := s.onboardingRepo.GetByID(ctx, onboardingID)
			if oErr != nil {
				return nil, oErr
			}
			mentorID := uint(0)
			mentorFullName := ""
			if onboarding != nil {
				if onboarding.MentorID != nil {
					mentorID = *onboarding.MentorID
				}
				if onboarding.Mentor != nil {
					mentorFullName = onboarding.Mentor.FullName
				} else if mentorID != 0 {
					if mentor, mErr := s.mentorRepo.GetByID(ctx, mentorID); mErr == nil {
						mentorFullName = mentor.FullName
					}
				}
			}
			return &dto.ManagerAssessmentResponse{
				OnboardingID:   onboardingID,
				MentorID:       mentorID,
				MentorFullName: mentorFullName,
			}, nil
		}
		return nil, err
	}

	mentorFullName := ""
	if assessment.Mentor != nil {
		mentorFullName = assessment.Mentor.FullName
	} else if assessment.MentorID != 0 {
		if mentor, mErr := s.mentorRepo.GetByID(ctx, assessment.MentorID); mErr == nil {
			mentorFullName = mentor.FullName
		}
	}

	return &dto.ManagerAssessmentResponse{
		ID:             assessment.ID,
		OnboardingID:   assessment.OnboardingID,
		MentorID:       assessment.MentorID,
		MentorFullName: mentorFullName,
		Comment:        assessment.Comment,
		Decision:       assessment.Decision,
		NewDate:        assessment.NewDate,
		AssessmentDate: assessment.AssessmentDate,
	}, nil
}