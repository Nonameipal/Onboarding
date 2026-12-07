package service

import (
	"context"
	"errors"
	"strings"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

func (s *onboardingService) SearchUsers(ctx context.Context, query string) ([]dto.UserResponse, error) {
	users, err := s.directory.Search(ctx, query, 20)
	if err != nil {
		return nil, err
	}

	result := make([]dto.UserResponse, 0, len(users))
	for _, u := range users {
		result = append(result, dto.UserResponse{
			ID:         u.ID,
			Login:      u.Login,
			FullName:   u.FullName,
			Email:      u.Email,
			Phone:      u.Phone,
			Position:   u.Position,
			Department: u.Department,
		})
	}
	return result, nil
}

func (s *onboardingService) GetMentors(ctx context.Context, status string) ([]dto.MentorResponse, error) {
	status, err := checkListStatus(status)
	if err != nil {
		return nil, err
	}
	mentors, err := s.mentorRepo.List(ctx, status)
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
	if req.AOEmployeeID <= 0 {
		return nil, errs.ErrInvalidInput
	}

	aoEmployee, err := s.directory.GetEmployee(ctx, req.AOEmployeeID)
	if err != nil {
		return nil, err
	}

	// Если сотрудник уже был наставником и его удалили — восстанавливаем запись.
	existing, err := s.mentorRepo.GetByAOEmployeeID(ctx, req.AOEmployeeID)
	if err != nil && !errors.Is(err, errs.ErrMentorNotFound) {
		return nil, err
	}
	if existing != nil {
		if existing.DeletedAt == nil {
			return nil, errs.ErrMentorAlreadyExists
		}
		existing.DeletedAt = nil
		applyDirectoryToMentor(existing, aoEmployee)
		if err := s.mentorRepo.Update(ctx, existing); err != nil {
			return nil, err
		}
		s.grantRole(ctx, existing.AOEmployeeID, domain.ServiceRoleMentor)
		resp := toMentorResponse(existing)
		return &resp, nil
	}

	mentor := domain.Mentor{AOEmployeeID: aoEmployee.ID}
	applyDirectoryToMentor(&mentor, aoEmployee)
	if err := s.mentorRepo.Create(ctx, &mentor); err != nil {
		return nil, err
	}
	s.grantRole(ctx, mentor.AOEmployeeID, domain.ServiceRoleMentor)

	resp := toMentorResponse(&mentor)
	return &resp, nil
}

func applyDirectoryToMentor(m *domain.Mentor, e *domain.DirectoryEmployee) {
	m.Login = e.Login
	m.FullName = e.FullName
	m.Email = e.Email
	m.Phone = e.Phone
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

	mentor, err := s.mentorRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.mentorRepo.Delete(ctx, id); err != nil {
		return err
	}
	s.revokeRole(ctx, mentor.AOEmployeeID, domain.ServiceRoleMentor)
	return nil
}

func toMentorResponse(m *domain.Mentor) dto.MentorResponse {
	return dto.MentorResponse{
		ID:           m.ID,
		AOEmployeeID: m.AOEmployeeID,
		Login:        m.Login,
		FullName:     m.FullName,
		Email:        m.Email,
		Phone:        m.Phone,
	}
}

func (s *onboardingService) RestoreMentor(ctx context.Context, id uint) error {
	if id == 0 {
		return errs.ErrInvalidInput
	}
	if err := s.mentorRepo.Restore(ctx, id); err != nil {
		return err
	}
	if mentor, err := s.mentorRepo.GetByID(ctx, id); err == nil {
		s.grantRole(ctx, mentor.AOEmployeeID, domain.ServiceRoleMentor)
	}
	return nil
}
