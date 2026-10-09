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
		errors.Is(err, errs.ErrTrainingTemplateNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, errs.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, errs.ErrOnboardingAlreadyStarted):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, errs.ErrEmployeeHasNoMentor):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}
