package service

import (
	"context"
	"strings"
	"time"

	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

func (s *onboardingService) CreateTask(ctx context.Context, onboardingID uint, req dto.CreateTaskRequest) (*dto.TaskResponse, error) {
	if onboardingID == 0 {
		return nil, errs.ErrInvalidInput
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errs.ErrInvalidInput
	}

	if _, err := s.onboardingRepo.GetByID(ctx, onboardingID); err != nil {
		return nil, err
	}

	if req.CuratorID != nil && *req.CuratorID != 0 {
		if _, err := s.mentorRepo.GetByID(ctx, *req.CuratorID); err != nil {
			return nil, err
		}
	}

	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "Новая"
	}

	now := time.Now()
	task := domain.Task{
		OnboardingID: onboardingID,
		Title:        title,
		Description:  strings.TrimSpace(req.Description),
		Deadline:     req.Deadline,
		CuratorID:    req.CuratorID,
		Status:       status,
		CreationDate: &now,
	}

	if err := s.taskRepo.Create(ctx, &task); err != nil {
		return nil, err
	}

	return s.toTaskResponse(ctx, &task), nil
}

func (s *onboardingService) UpdateTask(ctx context.Context, taskID uint, req dto.UpdateTaskRequest) (*dto.TaskResponse, error) {
	if taskID == 0 {
		return nil, errs.ErrInvalidInput
	}

	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, errs.ErrInvalidInput
		}
		task.Title = title
	}
	if req.Description != nil {
		task.Description = strings.TrimSpace(*req.Description)
	}
	if req.Deadline != nil {
		task.Deadline = req.Deadline
	}
	if req.CuratorID != nil {
		if *req.CuratorID != 0 {
			if _, err := s.mentorRepo.GetByID(ctx, *req.CuratorID); err != nil {
				return nil, err
			}
		}
		task.CuratorID = req.CuratorID
	}
	if req.Status != nil {
		status := strings.TrimSpace(*req.Status)
		task.Status = status
		if status == "Выполнена" || status == "Завершена" {
			if task.CompletionDate == nil {
				now := time.Now()
				task.CompletionDate = &now
			}
		} else {

			task.CompletionDate = nil
		}
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	return s.toTaskResponse(ctx, task), nil
}

func (s *onboardingService) DeleteTask(ctx context.Context, taskID uint) error {
	if taskID == 0 {
		return errs.ErrInvalidInput
	}
	return s.taskRepo.Delete(ctx, taskID)
}

func (s *onboardingService) GetTasks(ctx context.Context, onboardingID uint) ([]dto.TaskResponse, error) {
	if onboardingID == 0 {
		return nil, errs.ErrInvalidInput
	}

	if _, err := s.onboardingRepo.GetByID(ctx, onboardingID); err != nil {
		return nil, err
	}

	tasks, err := s.taskRepo.ListByOnboardingID(ctx, onboardingID)
	if err != nil {
		return nil, err
	}

	result := make([]dto.TaskResponse, 0, len(tasks))
	for i := range tasks {
		result = append(result, *s.toTaskResponse(ctx, &tasks[i]))
	}
	return result, nil
}

func (s *onboardingService) GetTaskProgress(ctx context.Context, onboardingID uint) (*dto.TaskProgressResponse, error) {
	if onboardingID == 0 {
		return nil, errs.ErrInvalidInput
	}

	if _, err := s.onboardingRepo.GetByID(ctx, onboardingID); err != nil {
		return nil, err
	}

	total, completed, err := s.taskRepo.CountByOnboardingID(ctx, onboardingID)
	if err != nil {
		return nil, err
	}

	var percent float64
	if total > 0 {
		percent = float64(completed) / float64(total) * 100
	}

	return &dto.TaskProgressResponse{
		OnboardingID:    onboardingID,
		TotalTasks:      total,
		CompletedTasks:  completed,
		ProgressPercent: percent,
	}, nil
}

func (s *onboardingService) toTaskResponse(ctx context.Context, t *domain.Task) *dto.TaskResponse {
	resp := &dto.TaskResponse{
		ID:             t.ID,
		OnboardingID:   t.OnboardingID,
		Title:          t.Title,
		Description:    t.Description,
		Deadline:       t.Deadline,
		CuratorID:      t.CuratorID,
		Status:         t.Status,
		CreationDate:   t.CreationDate,
		CompletionDate: t.CompletionDate,
	}
	if t.CuratorID != nil && *t.CuratorID != 0 {
		if mentor, err := s.mentorRepo.GetByID(ctx, *t.CuratorID); err == nil {
			resp.CuratorFullName = mentor.FullName
		}
	}
	return resp
}

func (s*onboardingService) GetTaskByID (ctx context.Context, taskID uint)(*dto.TaskResponse, error) { 
	if taskID==0 { 
		return nil, errs.ErrInvalidInput
	}
	task, err:=s.taskRepo.GetByID(ctx, taskID)
	if err!=nil { 
		return nil, err
	}
 return s.toTaskResponse(ctx, task), nil
}
