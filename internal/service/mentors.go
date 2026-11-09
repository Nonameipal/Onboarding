package service

import (
	"context"
	"strconv"
	"strings"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

func (s *onboardingService) SearchUsers(ctx context.Context, query string) ([]dto.UserResponse, error) {
	users, err := s.userRepo.Search(ctx, query, 20)
	if err != nil {
		return nil, err
	}

	result := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		result = append(result, dto.UserResponse{
			ID:       u.ID,
			Login:    u.GetLogin(),
			FullName: u.GetFullName(),
			Email:    u.Email,
			Phone:    u.Phone,
		})
	}
	return result, nil
}

func (s *onboardingService) GetMentors(ctx context.Context) ([]dto.MentorResponse, error) {
	mentors, err := s.mentorRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]dto.MentorResponse, 0, len(mentors))
	for i := range mentors {
		result = append(result, toMentorResponse(&mentors[i]))
	}
	return result, nil
}

func (s *onboardingService) GetMentorByID(ctx context.Context, id uint) (*dto.MentorResponse, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}
	mentor, err := s.mentorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toMentorResponse(mentor)
	return &resp, nil
}

func (s *onboardingService) CreateMentor(ctx context.Context, req dto.CreateMentorRequest) (*dto.MentorResponse, error) {
	if req.UserID == 0 {
		return nil, errs.ErrInvalidInput
	}

	user, err := s.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, errs.ErrNotFound
	}

	extID := strconv.FormatUint(uint64(req.UserID), 10)

	// 2. Проверяем, не назначен ли он уже ментором (включая удаленных)
	existing, err := s.mentorRepo.GetByExternalID(ctx, extID)
	if err == nil && existing != nil {
		if existing.DeletedAt != nil {

			existing.DeletedAt = nil
			if err := s.mentorRepo.Update(ctx, existing); err != nil {
				return nil, err
			}
			resp := toMentorResponse(existing)
			return &resp, nil
		}

		return nil, errs.ErrMentorAlreadyExists
	}

	mentor := domain.Mentor{
		UserID:     &req.UserID,
		ExternalID: extID,
		FullName:   user.GetFullName(),
		Email:      user.Email,
		Phone:      user.Phone,
	}

	if err := s.mentorRepo.Create(ctx, &mentor); err != nil {
		return nil, err
	}

	resp := toMentorResponse(&mentor)
	return &resp, nil
}

func (s *onboardingService) UpdateMentor(ctx context.Context, id uint, req dto.UpdateMentorRequest) (*dto.MentorResponse, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}
	mentor, err := s.mentorRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.FullName != nil {
		name := strings.TrimSpace(*req.FullName)
		if name == "" {
			return nil, errs.ErrInvalidInput
		}
		mentor.FullName = name
	}
	if req.Email != nil {
		mentor.Email = strings.TrimSpace(*req.Email)
	}
	if req.Phone != nil {
		mentor.Phone = strings.TrimSpace(*req.Phone)
	}
	if err := s.mentorRepo.Update(ctx, mentor); err != nil {
		return nil, err
	}
	resp := toMentorResponse(mentor)
	return &resp, nil
}

func (s *onboardingService) DeleteMentor(ctx context.Context, id uint) error {
	if id == 0 {
		return errs.ErrInvalidInput
	}

	hasActive, err := s.employeeRepo.HasActiveByMentorID(ctx, id)
	if err != nil {
		return err
	}
	if hasActive {
		return errs.ErrMentorHasActiveEmployees
	}

	return s.mentorRepo.Delete(ctx, id)
}

func toMentorResponse(m *domain.Mentor) dto.MentorResponse {
	var userID uint
	if m.UserID != nil {
		userID = *m.UserID
	} else if m.ExternalID != "" {
		if val, err := strconv.ParseUint(m.ExternalID, 10, 64); err == nil {
			userID = uint(val)
		}
	}

	return dto.MentorResponse{
		ID:       m.ID,
		UserID:   userID,
		FullName: m.FullName,
		Email:    m.Email,
		Phone:    m.Phone,
	}
}

func (s *onboardingService) RestoreMentor(ctx context.Context, id uint) error {
	if id == 0 {
		return errs.ErrInvalidInput
	}
	return s.mentorRepo.Restore(ctx, id)
}
