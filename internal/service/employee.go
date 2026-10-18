package service

import (
	"context"
	"strings"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

func (s *onboardingService) CreateEmployee(ctx context.Context, req dto.CreateEmployeeRequest) (*dto.EmployeeResponse, error) {
	fullName := strings.TrimSpace(req.FullName)
	phone := strings.TrimSpace(req.Phone)

	if fullName == "" || req.YearOfBirth <= 0 || phone == "" || req.MentorID == 0 {
		return nil, errs.ErrInvalidInput
	}

	_, err := s.mentorRepo.GetByID(ctx, req.MentorID)
	if err != nil {
		return nil, err
	}

	emp := domain.Employee{
		FullName:    fullName,
		YearOfBirth: req.YearOfBirth,
		Phone:       phone,
		MentorID:    &req.MentorID,
		IsActive:    true,
	}

	if err := s.employeeRepo.Create(ctx, &emp); err != nil {
		return nil, err
	}

	return &dto.EmployeeResponse{
		ID:          emp.ID,
		FullName:    emp.FullName,
		YearOfBirth: emp.YearOfBirth,
		Phone:       emp.Phone,
		MentorID:    emp.MentorID,
		IsActive:    emp.IsActive,
	}, nil
}

func (s *onboardingService) GetEmployees(ctx context.Context) ([]dto.EmployeeResponse, error) {
    employees, err := s.employeeRepo.List(ctx)
    if err != nil {
        return nil, err
    }

    result := make([]dto.EmployeeResponse, 0, len(employees))

    for _, emp := range employees {
        result = append(result, dto.EmployeeResponse{
            ID:          emp.ID,
            FullName:    emp.FullName,
            YearOfBirth: emp.YearOfBirth,
            Phone:       emp.Phone,
            MentorID:    emp.MentorID,
            IsActive:    emp.IsActive,
        })
    }

    return result, nil
}
