package errs

import "errors"

var (
	ErrNotFound                 = errors.New("not found")
	ErrEmployeeNotFound         = errors.New("employee not found")
	ErrMentorNotFound           = errors.New("mentor not found")
	ErrMentorAlreadyExists      = errors.New("пользователь уже является наставником")
	ErrOnboardingNotFound       = errors.New("onboarding not found")
	ErrOnboardingAlreadyStarted = errors.New("onboarding already started")
	ErrEmployeeHasNoMentor      = errors.New("employee has no mentor assigned")
	ErrInvalidInput             = errors.New("invalid input data")
	ErrWelcomeContentNotFound   = errors.New("welcome content not found")
	ErrTrainingTemplateNotFound = errors.New("training material not found")

	ErrTaskNotFound             = errors.New("task not found")
	ErrAssessmentNotFound       = errors.New("manager assessment not found")
	ErrInvalidDecision          = errors.New("invalid assessment decision")
	ErrDeadlineTooFar           = errors.New("new date exceeds 3 months limit")
	ErrNewDateRequired          = errors.New("new date is required for extension decision")
	ErrOnboardingHasNoMentor    = errors.New("onboarding has no mentor assigned")
	ErrOnboardingUpdate         = errors.New("error in update onboarings")
	ErrAsssesstmentNotFoud      = errors.New("error in Assesstment, not found")
	ErrFinalTestNotAvailable    = errors.New("итоговый тест доступен только после успешного прохождения онбординга руководителем")
	ErrQuestionNotFound         = errors.New("question not found")
	ErrFinalTestResetNotAllowed = errors.New("сброс теста доступен только если новичок не набрал 80%")
	ErrMentorHasActiveEmployees = errors.New("cant delete Mentor: He had students")
	ErrEmployeeAlreadyExists    = errors.New("сотрудник уже добавлен как новичок")

	ErrUnauthorized         = errors.New("требуется авторизация")
	ErrForbidden            = errors.New("недостаточно прав")
	ErrAOEmployeeNotFound   = errors.New("сотрудник не найден в ActiveOne")
	ErrActiveOneUnavailable = errors.New("ActiveOne недоступен")

	ErrFileTooLarge        = errors.New("файл слишком большой")
	ErrUnsupportedFileType = errors.New("такой тип файла не поддерживается")
)
