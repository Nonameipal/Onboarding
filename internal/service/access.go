package service

import (
	"context"
	"errors"
	"strings"

	auth "github.com/Nonameipal/AO"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
	"Onboarding/internal/service/ports"
)

type accessService struct {
	mentorRepo     ports.MentorRepository
	employeeRepo   ports.EmployeeRepository
	onboardingRepo ports.OnboardingRepository
	taskRepo       ports.TaskRepository
	directory      ports.EmployeeDirectory
}

func NewAccessService(
	mentorRepo ports.MentorRepository,
	employeeRepo ports.EmployeeRepository,
	onboardingRepo ports.OnboardingRepository,
	taskRepo ports.TaskRepository,
	directory ports.EmployeeDirectory,
) ports.AccessService {
	return &accessService{
		mentorRepo:     mentorRepo,
		employeeRepo:   employeeRepo,
		onboardingRepo: onboardingRepo,
		taskRepo:       taskRepo,
		directory:      directory,
	}
}

// ResolveActor определяет роли пользователя: super_admin и onboarding: hr — из токена ActiveOne,
// наставник и новичок — по записям в БД Онбординга.
func (s *accessService) ResolveActor(ctx context.Context, claims *auth.Claims) (*domain.Actor, error) {
	if claims == nil || claims.EmployeeID <= 0 {
		return nil, errs.ErrUnauthorized
	}

	actor := &domain.Actor{
		AOEmployeeID: claims.EmployeeID,
		Login:        claims.Login,
		FullName:     strings.TrimSpace(claims.LastName + " " + claims.FirstName),
		Email:        claims.Email,
		AORole:       claims.Role,
		IsSuperAdmin: claims.HasRole(auth.RoleSuperAdmin),
		IsHR:         claims.HasServiceRole(domain.ServiceName, domain.ServiceRoleHR),
	}

	mentor, err := s.mentorRepo.GetByAOEmployeeID(ctx, claims.EmployeeID)
	switch {
	case err == nil:
		if mentor.DeletedAt == nil {
			id := mentor.ID
			actor.MentorID = &id
		}
	case !errors.Is(err, errs.ErrMentorNotFound):
		return nil, err
	}

	employee, err := s.employeeRepo.GetByAOEmployeeID(ctx, claims.EmployeeID)
	switch {
	case err == nil:
		if employee.DeletedAt == nil && employee.IsActive {
			id := employee.ID
			actor.EmployeeID = &id
		}
	case !errors.Is(err, errs.ErrEmployeeNotFound):
		return nil, err
	}

	return actor, nil
}

func (s *accessService) GetOnboarding(ctx context.Context, id uint) (*domain.Onboarding, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}
	return s.onboardingRepo.GetByID(ctx, id)
}

func (s *accessService) GetTask(ctx context.Context, id uint) (*domain.Task, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}
	return s.taskRepo.GetByID(ctx, id)
}

func (s *accessService) Me(ctx context.Context, actor *domain.Actor) (*dto.MeResponse, error) {
	if actor == nil {
		return nil, errs.ErrUnauthorized
	}
	resp := &dto.MeResponse{
		AOEmployeeID: actor.AOEmployeeID,
		Login:        actor.Login,
		FullName:     actor.FullName,
		Email:        actor.Email,
		AORole:       actor.AORole,
		Roles:        actor.Roles(),
		IsAdmin:      actor.IsAdmin(),
		MentorID:     actor.MentorID,
		EmployeeID:   actor.EmployeeID,
	}
	if actor.EmployeeID != nil {
		onboarding, err := s.onboardingRepo.GetByEmployeeID(ctx, *actor.EmployeeID)
		switch {
		case err == nil:
			id := onboarding.ID
			resp.OnboardingID = &id
		case !errors.Is(err, errs.ErrNotFound):
			return nil, err
		}
	}
	return resp, nil
}
