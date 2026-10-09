package service

import (
	"context"

	"Onboarding/internal/delivery/dto"
)

func (s *onboardingService) GetMentors(ctx context.Context) ([]dto.MentorItemResponse, error) {
	mentors, err := s.mentorRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]dto.MentorItemResponse, 0, len(mentors))
	for _, m := range mentors {
		result = append(result, dto.MentorItemResponse{
			ID:       m.ID,
			FullName: m.FullName,
		})
	}
	return result, nil
}
