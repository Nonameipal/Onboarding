package http

import (
	"errors"
	"net/http"
	"strings"

	auth "github.com/Nonameipal/AO"
	"github.com/gin-gonic/gin"

	"Onboarding/internal/domain"
	"Onboarding/internal/errs"
)

const (
	ctxClaims     = "auth_claims"
	ctxActor      = "auth_actor"
	ctxOnboarding = "access_onboarding"
)

// TokenVerifier — проверка access-токена ActiveOne. Реализует *auth.Middleware из github.com/Nonameipal/AO.
type TokenVerifier interface {
	Verify(token string) (*auth.Claims, error)
}

// RequireAuth — то же, что authMiddleware.RequireAuth в Post, только для Gin:
// проверяет Bearer-токен ActiveOne по JWKS и определяет роли пользователя в Онбординге.
func (h *Handler) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		token = strings.TrimSpace(token)
		if !ok || token == "" {
			abortWithError(c, http.StatusUnauthorized, "требуется авторизация")
			return
		}

		claims, err := h.verifier.Verify(token)
		if errors.Is(err, auth.ErrKeysUnavailable) {
			abortWithError(c, http.StatusServiceUnavailable, "сервис авторизации временно недоступен")
			return
		}
		if err != nil || claims == nil || claims.EmployeeID <= 0 {
			abortWithError(c, http.StatusUnauthorized, auth.ErrTokenInvalid.Error())
			return
		}

		actor, err := h.accessService.ResolveActor(c.Request.Context(), claims)
		if err != nil {
			RespondWithError(c, err)
			c.Abort()
			return
		}

		c.Set(ctxClaims, claims)
		c.Set(ctxActor, actor)
		c.Next()
	}
}

// RequireAdmin — роль onboarding: hr или super_admin ActiveOne.
func (h *Handler) RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !currentActor(c).IsAdmin() {
			abortWithError(c, http.StatusForbidden, errs.ErrForbidden.Error())
			return
		}
		c.Next()
	}
}

// RequireAnyRole — пользователь должен иметь хотя бы одну из ролей Онбординга.
func (h *Handler) RequireAnyRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		actor := currentActor(c)
		for _, role := range roles {
			if (role == domain.RoleAdmin && actor.IsAdmin()) ||
				(role == domain.RoleMentor && actor.IsMentor()) ||
				(role == domain.RoleNewcomer && actor.IsNewcomer()) {
				c.Next()
				return
			}
		}
		abortWithError(c, http.StatusForbidden, errs.ErrForbidden.Error())
	}
}

// RequireOnboardingAccess — доступ к онбордингу из пути (:param) в одной из ролей:
// admin — любой онбординг, mentor — где он наставник, newcomer — свой.
func (h *Handler) RequireOnboardingAccess(param string, roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := parseIDParam(c, param)
		if err != nil || id == 0 {
			RespondWithError(c, errs.ErrInvalidInput)
			c.Abort()
			return
		}
		onboarding, err := h.accessService.GetOnboarding(c.Request.Context(), id)
		if err != nil {
			RespondWithError(c, err)
			c.Abort()
			return
		}
		if !currentActor(c).CanAccessOnboarding(onboarding, roles...) {
			abortWithError(c, http.StatusForbidden, errs.ErrForbidden.Error())
			return
		}
		c.Set(ctxOnboarding, onboarding)
		c.Next()
	}
}

// RequireTaskAccess — доступ к задаче через её онбординг.
func (h *Handler) RequireTaskAccess(param string, roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := parseIDParam(c, param)
		if err != nil || id == 0 {
			RespondWithError(c, errs.ErrInvalidInput)
			c.Abort()
			return
		}
		task, err := h.accessService.GetTask(c.Request.Context(), id)
		if err != nil {
			RespondWithError(c, err)
			c.Abort()
			return
		}
		onboarding, err := h.accessService.GetOnboarding(c.Request.Context(), task.OnboardingID)
		if err != nil {
			RespondWithError(c, err)
			c.Abort()
			return
		}
		if !currentActor(c).CanAccessOnboarding(onboarding, roles...) {
			abortWithError(c, http.StatusForbidden, errs.ErrForbidden.Error())
			return
		}
		c.Next()
	}
}

func currentActor(c *gin.Context) *domain.Actor {
	value, ok := c.Get(ctxActor)
	if !ok {
		return nil
	}
	actor, _ := value.(*domain.Actor)
	return actor
}

func abortWithError(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message})
}

// CorsMiddleware — как в Post.
func CorsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusOK)
			return
		}
		c.Next()
	}
}
