package service

import (
	"context"

	"Onboarding/internal/logger"
)

func (s *onboardingService) grantRole(ctx context.Context, aoEmployeeID int64, role string) {
	if err := s.directory.AddRole(context.WithoutCancel(ctx), aoEmployeeID, role); err != nil {
		logger.GetLogger().Error().Err(err).
			Int64("ao_employee_id", aoEmployeeID).Str("role", role).
			Msg("не удалось выдать роль в ActiveOne")
	}
}

func (s *onboardingService) revokeRole(ctx context.Context, aoEmployeeID int64, role string) {
	if err := s.directory.RemoveRole(context.WithoutCancel(ctx), aoEmployeeID, role); err != nil {
		logger.GetLogger().Error().Err(err).
			Int64("ao_employee_id", aoEmployeeID).Str("role", role).
			Msg("не удалось снять роль в ActiveOne")
	}
}
