package http

import (
	"errors"
	"net/http"

	"Onboarding/internal/errs"

	"github.com/gin-gonic/gin"
)

func RespondWithError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, errs.ErrNotFound),
		errors.Is(err, errs.ErrEmployeeNotFound),
		errors.Is(err, errs.ErrMentorNotFound),
		errors.Is(err, errs.ErrOnboardingNotFound),
		errors.Is(err, errs.ErrWelcomeContentNotFound),
		errors.Is(err, errs.ErrTrainingTemplateNotFound),
		errors.Is(err, errs.ErrTaskNotFound),
		errors.Is(err, errs.ErrAssessmentNotFound),
		errors.Is(err, errs.ErrQuestionNotFound),
		errors.Is(err, errs.ErrAOEmployeeNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, errs.ErrFileTooLarge):
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": err.Error()})
	case errors.Is(err, errs.ErrInvalidInput),
		errors.Is(err, errs.ErrUnsupportedFileType),
		errors.Is(err, errs.ErrInvalidDecision),
		errors.Is(err, errs.ErrDeadlineTooFar),
		errors.Is(err, errs.ErrNewDateRequired),
		errors.Is(err, errs.ErrFinalTestNotAvailable),
		errors.Is(err, errs.ErrFinalTestResetNotAllowed):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, errs.ErrOnboardingAlreadyStarted),
		errors.Is(err, errs.ErrMentorAlreadyExists),
		errors.Is(err, errs.ErrMentorHasActiveEmployees),
		errors.Is(err, errs.ErrEmployeeAlreadyExists):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, errs.ErrEmployeeHasNoMentor),
		errors.Is(err, errs.ErrOnboardingHasNoMentor):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, errs.ErrUnauthorized):
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, errs.ErrForbidden):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, errs.ErrActiveOneUnavailable):
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}
