package http

import (
	"net/http"
	"Onboarding/internal/delivery/dto"
	"Onboarding/internal/errs"
	"github.com/gin-gonic/gin"
)

func (h *Handler) GetFinalTest(c *gin.Context) {
	onboardingID, err := parseIDParam(c, "id")
	if err != nil { RespondWithError(c, errs.ErrInvalidInput); return }

	res, err := h.onboardingService.GetFinalTest(c.Request.Context(), onboardingID)
	if err != nil { RespondWithError(c, err); return }
	c.JSON(http.StatusOK, res)
}

func (h *Handler) SubmitFinalTest(c *gin.Context) {
	onboardingID, err := parseIDParam(c, "id")
	if err != nil { RespondWithError(c, errs.ErrInvalidInput); return }

	var req dto.SubmitTestRequest
	if err := c.ShouldBindJSON(&req); err != nil { RespondWithError(c, errs.ErrInvalidInput); return }

	res, err := h.onboardingService.SubmitFinalTest(c.Request.Context(), onboardingID, req)
	if err != nil { RespondWithError(c, err); return }
	c.JSON(http.StatusOK, res)
}