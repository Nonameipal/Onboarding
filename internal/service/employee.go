package service

import (
	"context"
	"errors"
	"strings"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

func (s *onboardingService) GetEmployees(ctx context.Context, status string) ([]dto.EmployeeResponse, error) {
	status, err := checkListStatus(status)
	if err != nil {
		return nil, err
	}
	employees, err := s.employeeRepo.List(ctx, status)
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
	if req.AOEmployeeID <= 0 || req.MentorID == 0 {
		return nil, errs.ErrInvalidInput
	}
	if req.YearOfBirth != 0 && req.YearOfBirth <= 1900 {
		return nil, errs.ErrInvalidInput
	}

	mentor, err := s.mentorRepo.GetByID(ctx, req.MentorID)
	if err != nil {
		return nil, err
	}

	aoEmployee, err := s.directory.GetEmployee(ctx, req.AOEmployeeID)
	if err != nil {
		return nil, err
	}

	phone := strings.TrimSpace(req.Phone)
	if phone == "" {
		phone = aoEmployee.Phone
	}

	// Если новичка уже добавляли и удалили — восстанавливаем запись.
	existing, err := s.employeeRepo.GetByAOEmployeeID(ctx, req.AOEmployeeID)
	if err != nil && !errors.Is(err, errs.ErrEmployeeNotFound) {
		return nil, err
	}
	emp := existing
	if emp != nil && emp.DeletedAt == nil {
		return nil, errs.ErrEmployeeAlreadyExists
	}
	if emp == nil {
		emp = &domain.Employee{AOEmployeeID: aoEmployee.ID}
	}
	emp.Login = aoEmployee.Login
	emp.FullName = aoEmployee.FullName
	emp.Email = aoEmployee.Email
	emp.Phone = phone
	emp.YearOfBirth = req.YearOfBirth
	emp.MentorID = &req.MentorID
	emp.Mentor = mentor
	emp.IsActive = true
	emp.DeletedAt = nil

	if emp.ID == 0 {
		err = s.employeeRepo.Create(ctx, emp)
	} else {
		err = s.employeeRepo.Update(ctx, emp)
	}
	if err != nil {
		return nil, err
	}
	s.grantRole(ctx, emp.AOEmployeeID, domain.ServiceRoleBasic)

	resp := toEmployeeResponse(emp)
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
	wasActive := emp.IsActive
	if req.IsActive != nil {
		emp.IsActive = *req.IsActive
	}

	if err := s.employeeRepo.Update(ctx, emp); err != nil {
		return nil, err
	}
	switch {
	case wasActive && !emp.IsActive:
		s.revokeRole(ctx, emp.AOEmployeeID, domain.ServiceRoleBasic)
	case !wasActive && emp.IsActive:
		s.grantRole(ctx, emp.AOEmployeeID, domain.ServiceRoleBasic)
	}

	resp := toEmployeeResponse(emp)
	return &resp, nil
}

func (s *onboardingService) DeleteEmployee(ctx context.Context, id uint) error {
	if id == 0 {
		return errs.ErrInvalidInput
	}
	emp, err := s.employeeRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.employeeRepo.Delete(ctx, id); err != nil {
		return err
	}
	s.revokeRole(ctx, emp.AOEmployeeID, domain.ServiceRoleBasic)
	return nil
}

func toEmployeeResponse(emp *domain.Employee) dto.EmployeeResponse {
	resp := dto.EmployeeResponse{
		ID:           emp.ID,
		AOEmployeeID: emp.AOEmployeeID,
		Login:        emp.Login,
		FullName:     emp.FullName,
		YearOfBirth:  emp.YearOfBirth,
		Email:        emp.Email,
		Phone:        emp.Phone,
		MentorID:     emp.MentorID,
		IsActive:     emp.IsActive,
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
	if err := s.employeeRepo.Restore(ctx, id); err != nil {
		return err
	}
	if emp, err := s.employeeRepo.GetByID(ctx, id); err == nil && emp.IsActive {
		s.grantRole(ctx, emp.AOEmployeeID, domain.ServiceRoleBasic)
	}
	return nil
}
