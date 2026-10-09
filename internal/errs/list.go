package errs

import "errors"

var (
	ErrNotFound                 = errors.New("not found")
	ErrEmployeeNotFound         = errors.New("employee not found")
	ErrMentorNotFound           = errors.New("mentor not found")
	ErrOnboardingNotFound       = errors.New("onboarding not found")
	ErrOnboardingAlreadyStarted = errors.New("onboarding already started")
	ErrEmployeeHasNoMentor      = errors.New("employee has no mentor assigned")
	ErrInvalidInput             = errors.New("invalid input data")
	ErrWelcomeContentNotFound   = errors.New("welcome content not found")
	ErrTrainingTemplateNotFound = errors.New("training material not found")
)
