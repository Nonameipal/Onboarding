package service

import (
	"context"
	"strings"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

func (s *onboardingService) GetEmployees(ctx context.Context) ([]dto.EmployeeResponse, error) {
	employees, err := s.employeeRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]dto.EmployeeResponse, 0, len(employees))
	for i := range employees {
		result = append(result, toEmployeeResponse(&employees[i]))
	}
	return result, nil
}

func (s *onboardingService) GetEmployeeByID(ctx context.Context, id uint) (*dto.EmployeeResponse, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}
	emp, err := s.employeeRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := toEmployeeResponse(emp)
	return &resp, nil
}

func (s *onboardingService) CreateEmployee(ctx context.Context, req dto.CreateEmployeeRequest) (*dto.EmployeeResponse, error) {
	fullName := strings.TrimSpace(req.FullName)
	phone := strings.TrimSpace(req.Phone)

	if fullName == "" || req.YearOfBirth <= 1900 || phone == "" || req.MentorID == 0 {
		return nil, errs.ErrInvalidInput
	}

	mentor, err := s.mentorRepo.GetByID(ctx, req.MentorID)
	if err != nil {
		return nil, err
	}

	emp := domain.Employee{
		FullName:    fullName,
		YearOfBirth: req.YearOfBirth,
		Phone:       phone,
		MentorID:    &req.MentorID,
		Mentor:      mentor,
		IsActive:    true,
	}

	if err := s.employeeRepo.Create(ctx, &emp); err != nil {
		return nil, err
	}

	resp := toEmployeeResponse(&emp)
	return &resp, nil
}

func (s *onboardingService) UpdateEmployee(ctx context.Context, id uint, req dto.UpdateEmployeeRequest) (*dto.EmployeeResponse, error) {
	if id == 0 {
		return nil, errs.ErrInvalidInput
	}

	emp, err := s.employeeRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.FullName != nil {
		name := strings.TrimSpace(*req.FullName)
		if name == "" {
			return nil, errs.ErrInvalidInput
		}
		emp.FullName = name
	}
	if req.YearOfBirth != nil {
		if *req.YearOfBirth <= 1900 {
			return nil, errs.ErrInvalidInput
		}
		emp.YearOfBirth = *req.YearOfBirth
	}
	if req.Phone != nil {
		phone := strings.TrimSpace(*req.Phone)
		if phone == "" {
			return nil, errs.ErrInvalidInput
		}
		emp.Phone = phone
	}
	if req.MentorID != nil {
		if *req.MentorID == 0 {
			emp.MentorID = nil
			emp.Mentor = nil
		} else {
			mentor, err := s.mentorRepo.GetByID(ctx, *req.MentorID)
			if err != nil {
				return nil, err
			}
			emp.MentorID = req.MentorID
			emp.Mentor = mentor
		}
	}
	if req.IsActive != nil {
		emp.IsActive = *req.IsActive
	}

	if err := s.employeeRepo.Update(ctx, emp); err != nil {
		return nil, err
	}

	resp := toEmployeeResponse(emp)
	return &resp, nil
}

func (s *onboardingService) DeleteEmployee(ctx context.Context, id uint) error {
	if id == 0 {
		return errs.ErrInvalidInput
	}
	return s.employeeRepo.Delete(ctx, id)
}

func toEmployeeResponse(emp *domain.Employee) dto.EmployeeResponse {
	resp := dto.EmployeeResponse{
		ID:          emp.ID,
		FullName:    emp.FullName,
		YearOfBirth: emp.YearOfBirth,
		Phone:       emp.Phone,
		MentorID:    emp.MentorID,
		IsActive:    emp.IsActive,
	}
	if emp.Mentor != nil {
		resp.MentorFullName = emp.Mentor.FullName
	}
	return resp
}

func (s*onboardingService) RestoreEmployee( ctx context.Context, id uint) error { 
	if id==0 { 
		return errs.ErrInvalidInput
	}
	return s.employeeRepo.Restore(ctx, id)
}
